param(
    [ValidatePattern('^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$')]
    [string]$Version = 'local',
    [ValidateSet('linux/amd64', 'linux/arm64')]
    [string]$Platform = 'linux/amd64',
    [ValidatePattern('^[a-z0-9][a-z0-9._:/-]*$')]
    [string]$ImagePrefix = 'sitehub',
    [string]$OutputDirectory = 'output/cloud',
    [switch]$SkipNpmInstall,
    [switch]$ConfigOnly
)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$utf8WithoutBom = New-Object Text.UTF8Encoding($false)

function Write-UnixText {
    param([string]$Path, [string]$Content)
    [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Path)) | Out-Null
    [IO.File]::WriteAllText($Path, $Content.Replace("`r`n", "`n"), $utf8WithoutBom)
}

function Copy-DeploymentText {
    param([string]$Source, [string]$Destination)
    Write-UnixText -Path $Destination -Content ([IO.File]::ReadAllText((Join-Path $projectRoot $Source)))
}

function Invoke-Checked {
    param([string]$Program, [string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}

$outputRoot = if ([IO.Path]::IsPathRooted($OutputDirectory)) {
    [IO.Path]::GetFullPath($OutputDirectory)
} else {
    [IO.Path]::GetFullPath((Join-Path $projectRoot $OutputDirectory))
}
$bundleName = 'sitehub-' + $Version + $(if ($ConfigOnly) { '-config-preview' } else { '' })
$bundleDir = Join-Path $outputRoot $bundleName
$bundleArchive = Join-Path $outputRoot ($bundleName + '.tar.gz')
$baseToolsArchive = Join-Path $outputRoot ($bundleName + '-base-tools.tar.gz')
if ((Test-Path -LiteralPath $bundleDir) -or (Test-Path -LiteralPath $bundleArchive) -or (Test-Path -LiteralPath $baseToolsArchive)) {
    throw "Release output already exists: $bundleName. Choose a new version or output directory."
}
Get-Command tar -ErrorAction Stop | Out-Null
if (-not $ConfigOnly) {
    foreach ($program in @('go', 'node', 'npm')) { Get-Command $program -ErrorAction Stop | Out-Null }
}
[IO.Directory]::CreateDirectory($bundleDir) | Out-Null
$artifactDir = Join-Path $bundleDir 'artifacts'
[IO.Directory]::CreateDirectory($artifactDir) | Out-Null

# The release has an explicit file allowlist. Never copy .env, repository state,
# Go/web source trees, tests, databases, uploaded content or dependency caches.
Copy-DeploymentText 'deploy/docker-compose.yaml' (Join-Path $bundleDir 'docker-compose.yaml')
Copy-DeploymentText 'deploy/docker-compose.build.yaml' (Join-Path $bundleDir 'docker-compose.build.yaml')
Copy-DeploymentText 'deploy/cloud/README.md' (Join-Path $bundleDir 'README.md')
foreach ($imageFile in @('go.Dockerfile', 'gateway.Dockerfile', 'web.Dockerfile', 'runtime.Dockerfile')) {
    Copy-DeploymentText ("deploy/cloud/images/" + $imageFile) (Join-Path $bundleDir ("images/" + $imageFile))
}
foreach ($runtimeScript in @('common.sh', 'build-images.sh', 'export-base-images.sh', 'init.sh', 'start.sh')) {
    Copy-DeploymentText ("deploy/cloud/runtime/" + $runtimeScript) (Join-Path $bundleDir $runtimeScript)
}
foreach ($configuration in @('rbac-api.yaml', 'rbac-rpc.yaml', 'blog-api.yaml', 'product-api.yaml')) {
    Copy-DeploymentText ("deploy/config/" + $configuration) (Join-Path $bundleDir ("config/" + $configuration))
    Copy-DeploymentText ("deploy/etcd/config/" + $configuration) (Join-Path $bundleDir ("etcd/config/" + $configuration))
}
foreach ($configuration in @('gateway.yaml', 'gatewayctl.yaml')) {
    Copy-DeploymentText ("deploy/gateway/" + $configuration) (Join-Path $bundleDir ("gateway/" + $configuration))
}
Copy-DeploymentText 'gateway/etc/routes.json' (Join-Path $bundleDir 'gateway/routes.json')
foreach ($example in @('remote-nginx.conf', 'public-ip.nginx.conf')) {
    Copy-DeploymentText ("gateway/etc/example/" + $example) (Join-Path $bundleDir ("gateway/examples/" + $example))
}
Copy-DeploymentText 'deploy/cloud/console.yaml' (Join-Path $bundleDir 'gateway/console.yaml')
Copy-DeploymentText 'deploy/cloud/standalone.compose.yaml' (Join-Path $bundleDir 'gateway/standalone.compose.yaml')
Copy-DeploymentText 'deploy/etcd/README.md' (Join-Path $bundleDir 'etcd/README.md')
$environmentExample = [IO.File]::ReadAllText((Join-Path $projectRoot 'deploy/.env.example'))
$environmentExample = [regex]::Replace($environmentExample, '(?m)^IMAGE_PREFIX=[^\r\n]*', 'IMAGE_PREFIX=' + $ImagePrefix)
$environmentExample = [regex]::Replace($environmentExample, '(?m)^IMAGE_TAG=[^\r\n]*', 'IMAGE_TAG=' + $Version)
$environmentExample = [regex]::Replace($environmentExample, '(?m)^IMAGE_PLATFORM=[^\r\n]*', 'IMAGE_PLATFORM=' + $Platform)
Write-UnixText (Join-Path $bundleDir '.env.example') $environmentExample

$goTargets = [ordered]@{
    'rbac-api' = 'service/rbac/api'; 'rbac-rpc' = 'service/rbac/rpc'
    'blog-api' = 'service/blog/api'
    'product-api' = 'service/product/api'
    'gateway' = 'gateway'; 'bootstrap' = 'tools/bootstrap'; 'gatewayctl' = 'tools/gatewayctl'; 'configctl' = 'tools/configctl'
}
$imageNames = @($goTargets.Keys) + @('web-product', 'web-blog', 'web-admin')
$images = @($imageNames | ForEach-Object { $ImagePrefix + '/' + $_ + ':' + $Version })
Write-UnixText (Join-Path $bundleDir 'images.list') (($images -join "`n") + "`n")

if ($ConfigOnly) {
    Write-UnixText (Join-Path $bundleDir 'PREVIEW_ONLY') "Configuration preview only. Compiled artifacts are absent; do not deploy this preview.`n"
} else {
    $previousEnvironment = @{}
    foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED')) {
        $previousEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
    }
    Push-Location $projectRoot
    try {
        Push-Location (Join-Path $projectRoot 'web')
        try {
            if (-not $SkipNpmInstall) { Invoke-Checked 'npm' @('ci', '--ignore-scripts') }
            Invoke-Checked 'npm' @('run', 'build')
        } finally { Pop-Location }
        $env:GOOS = 'linux'
        $env:GOARCH = $Platform.Split('/')[1]
        $env:CGO_ENABLED = '0'
        foreach ($entry in $goTargets.GetEnumerator()) {
            Write-Host ('Compiling ' + $entry.Key + ' for ' + $Platform)
            Invoke-Checked 'go' @('build', '-p', '2', '-trimpath', '-ldflags', '-s -w', '-o', (Join-Path $artifactDir $entry.Key), ('./' + $entry.Value))
        }
        foreach ($app in @('product', 'blog', 'admin')) {
            $distSource = Join-Path $projectRoot ("web/" + $app + '/dist')
            if (-not (Test-Path -LiteralPath (Join-Path $distSource 'index.html'))) { throw "Missing built frontend: $app" }
            $distTarget = Join-Path $artifactDir ("web/" + $app + '/dist')
            [IO.Directory]::CreateDirectory($distTarget) | Out-Null
            foreach ($distFile in (Get-ChildItem -LiteralPath $distSource -File -Recurse)) {
                if ($distFile.Extension -in @('.map', '.ts', '.vue')) { continue }
                $distRelative = $distFile.FullName.Substring($distSource.Length + 1)
                $distDestination = Join-Path $distTarget $distRelative
                [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($distDestination)) | Out-Null
                [IO.File]::Copy($distFile.FullName, $distDestination, $false)
            }
            Invoke-Checked 'node' @('scripts/build-frontend-runtime.mjs', $app, (Join-Path $artifactDir ("web/" + $app + '/server/start.mjs')))
        }
    } finally {
        Pop-Location
        foreach ($name in $previousEnvironment.Keys) { [Environment]::SetEnvironmentVariable($name, $previousEnvironment[$name], 'Process') }
    }
    $checksums = foreach ($artifact in (Get-ChildItem -LiteralPath $artifactDir -File -Recurse | Sort-Object FullName)) {
        $relative = $artifact.FullName.Substring($bundleDir.Length + 1).Replace('\', '/')
        (Get-FileHash -LiteralPath $artifact.FullName -Algorithm SHA256).Hash.ToLowerInvariant() + '  ' + $relative
    }
    Write-UnixText (Join-Path $bundleDir 'artifacts.sha256') (($checksums -join "`n") + "`n")
}
Write-UnixText (Join-Path $bundleDir 'release.json') (([ordered]@{
    version = $Version; platform = $Platform; configurationPreview = [bool]$ConfigOnly
    images = $images
} | ConvertTo-Json -Depth 4) + "`n")
Invoke-Checked 'tar' @('-czf', $bundleArchive, '-C', $outputRoot, $bundleName)
Invoke-Checked 'tar' @('-czf', $baseToolsArchive, '-C', $bundleDir, 'export-base-images.sh', 'images/runtime.Dockerfile')
Write-Host ('Created deployment bundle: ' + $bundleArchive)
Write-Host ('Created local VM base-image preparation tools: ' + $baseToolsArchive)
if ($ConfigOnly) { Write-Host 'Preview contains no compiled artifacts. Run without -ConfigOnly to build the deployable bundle.' }
else { Write-Host 'Prepare/export base images on the local VM with the base-tools archive; upload/import them on the cloud, then run build-images.sh, init.sh and start.sh from the deployment bundle.' }
