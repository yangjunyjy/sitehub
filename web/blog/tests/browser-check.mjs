import assert from "node:assert/strict";
import { mkdir } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";
import { checkJournalLayout } from "./journal-layout.mjs";
import { checkProjects } from "./projects.mjs";
import { readerArticle, checkReaderLayout } from "./reader-layout.mjs";
import { createFrontendServer } from "../server/server.mjs";

// Fixtures isolate full reader workflows from real member accounts and published content.
const dist = fileURLToPath(new URL("../dist/", import.meta.url));
const artifacts = fileURLToPath(new URL("../.artifacts/", import.meta.url));
await mkdir(artifacts, { recursive: true });
const server = createFrontendServer({ dist });
await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const origin = `http://127.0.0.1:${server.address().port}`;
const browser = await chromium.launch({
  channel: process.env.PLAYWRIGHT_CHANNEL || "chrome",
  headless: true,
});
const errors = [];
const context = await browser.newContext({
  viewport: { width: 1440, height: 1000 },
});
let signedIn = false;
let registeredEmail = "";
let customPaths = false;
let codeAttempts = 0;
let liked = false;
let savedIn = null;
const reader = {id:"99", email:"reader@example.test"};
const folders = [{id:"0", name:"默认收藏夹"}];
const interaction = () => ({liked, likes:Number(liked), favorited:savedIn!==null,
  favorites:Number(savedIn!==null), folderId:savedIn ?? "0"});
const apiFixture = async (route) => {
  const path = new URL(route.request().url()).pathname;
  if (path.endsWith("/members/me") && !signedIn)
    return route.fulfill({
      status: 401,
      json: { code: 401, message: "请先登录" },
    });
  let data = { items: [], total: 0 };
  if (path.endsWith("/menus/public"))
    data.items = [
      { name: '首页', component: 'home/index', path: '/' },
      { name: '内容', path: '/explore', children: [
        {name: '分类', component: 'categories/index', path: '/categories'},
        {name: '标签', component: 'tags/index', path: '/tags'},
        {name: '归档', component: 'archives/index', path: '/archives'}]},
      { name: '友链', component: 'friends/index', path: '/friends' },
      { name: '关于', component: 'about/index', path: '/about' },
      { name: '留言', component: 'messages/index', path: '/messages' },
    ];
  if (path.endsWith("/articles")) {
    const params = new URL(route.request().url()).searchParams;
    const pageSize = Number(params.get("pageSize")), page = Number(params.get("page"));
    const titles = ["deploy 工具简介", "Go 模块的版本管理", "博客启程", "秋天的山路", "终端里的日常", "一次慢查询的排查", "写在雨过天晴之后", "为小站搭一间书房", "部署手记", "在命令行里听雨"];
    const records = titles.map((title, index) => ({
      id: String(index + 1), title, publishedAt: "2026-11-" + (21 - index), views: 12 - index,
      isTop: index === 0, category: {id:"1", name:index % 2 ? "随笔" : "开发手记"},
      tags: index % 2 ? [] : [{id:"2", name:"golang"}],
      cover: index === 1 ? "/test-article-cover.svg" : "",
      summary: index === 1 ? "从一个 go.mod 文件开始，整理项目的依赖和版本。" : "",
    }));
    const matching = params.has("categoryID") ? records.slice(0, 3) : records;
    data = { items: matching.slice((page - 1) * pageSize, page * pageSize), total: matching.length };
  }
  if (path.endsWith("/members/logout") && route.request().method() === "POST") signedIn = false;
  if (path.endsWith("/about")) data = { name: '云间小记', bio: '这里放着开发笔记，也放着周末沿河散步时记下的小事。', skills: ['Go', '运维', '摄影'], location: '杭州', homeVerse: '在文字的星河里，记录生活的光与热', homeAnimation: true };
  if (path.endsWith('/friends')) data.items = [
    ['夏末的猫', '记录开发日常和窗边的小事。'], ['工具小记', '分享每天用到的小工具。'],
    ['空白之地', '在代码和文字之间寻找平衡。'], ['山间木屋', '写点技术，也记四季的风景。'],
    ['阿树的笔记', '学习笔记和项目实践。'], ['晚风小栈', '关于读书和散步的随笔。'],
    ['猫鸣的博客', '前端、设计和生活碎片。'], ['旅人手记', '旅行途中的山河与见闻。'],
  ].map(([name, description], index) => ({ id: String(index + 1), name, description, url: `https://example.org/friend/${index + 1}` }));
  if (path.endsWith('/menus/public')) data.items.push({ name: '站外手记', pageType: 'external', externalUrl: 'https://example.org/notes' });
  if (path.endsWith('/messages') && !new URL(route.request().url()).searchParams.has('articleId')) {
    const second = new URL(route.request().url()).searchParams.get('page') === '2';
    data = { total: 11, items: [{ id: second ? '1' : '11', nickname: '星旅客', content: second ? '前一页的星光' : '新到的星光' }] };
  }
  if (path.endsWith("/articles/detail"))
    data = {
      id: "1",
      title: "Isolated article fixture",
      content_format: "markdown",
      content:
        "# Reader heading\n\n" + 'A paragraph.\n\n'.repeat(65) + "<script>window.untrustedArticle=true</script>",
      tags: [],
    };
  if (path.endsWith("/articles/detail") && new URL(route.request().url()).searchParams.get("id") === "2")
    data=readerArticle("markdown");
  if (path.endsWith("/articles/detail") && new URL(route.request().url()).searchParams.get("id") === "3")
    data=readerArticle("html");
  const post = route.request().method() === "POST";
  const values = post ? route.request().postDataJSON() : {};
  if(path.endsWith("/members/me")) data=reader;
  if(path.endsWith("/members/code")) {
    if (++codeAttempts === 1) return route.fulfill({status:503,json:{code:503}});
    data={};
  }
  if (path.endsWith("/menus/public") && customPaths) {
    for (const [component,path] of [["login","/signin"],["register","/join"],["account","/library"],["article","/read"]])
      data.items.push({name:component,path,component:component+"/index"});
  }
  if(path.endsWith("/members/register")) {
    assert.equal(values.username, "reader99");
    assert.equal(values.nickname, "林间读者");
    registeredEmail=values.email;
    Object.assign(reader, {username:values.username, nickname:values.nickname});
  }
  if(path.endsWith("/members/profile")) {
    assert(signedIn);
    Object.assign(reader, values);
    data=reader;
  }
  if(path.endsWith("/members/password/code")) assert.equal(values.email, reader.email);
  if(path.endsWith("/members/password/reset")) assert.deepEqual(values, {email:reader.email, password:"Recovered456!",code:"789012"});
  if(path.endsWith("/members/login")){
    assert([registeredEmail, reader.username].includes(values.account));
    signedIn=true;
    data={user:reader};
  }
  if(path.endsWith("/articles/like")) {assert(signedIn); liked=values.liked;}
  if(path.endsWith("/articles/favorite")) {assert(signedIn); savedIn=values.favorited?String(values.folderId):null;}
  if(/\/articles\/(interaction|favorite|like)$/.test(path)) data=interaction();
  if(path.endsWith("/favorites/folders")) {
    assert(signedIn);
    if(post) {
      data={id:String(folders.length),name:values.name,count:0};
      folders.push(data);
    } else data={items:folders.map(folder=>({...folder,count:Number(savedIn===folder.id)}))};
  }
  if(path.endsWith("/favorites/articles")){
    assert(signedIn);
    const selected=new URL(route.request().url()).searchParams.get("folderId");
    const items=selected===savedIn?[{id:"1",title:"Isolated article fixture",savedAt:"2026-01-01T12:00:00Z"}]:[];
    data={items,total:items.length};
  }
  if(path.endsWith("/favorites/folders/delete")) {
    const index = folders.findIndex(folder => folder.id === String(values.folderId));
    assert(signedIn && index > 0);
    if (savedIn === folders[index].id) savedIn = "0";
    folders.splice(index, 1);
    data = {};
  }
  if(path.endsWith("/messages") && !post && new URL(route.request().url()).searchParams.has("articleId"))
    data={items:[{id:"24",nickname:"晴川",content:"谢谢分享👏"}],total:1};
  if(post && (path.endsWith("/messages") || path.endsWith("/friends"))) {
    assert(signedIn);
    data={id:"1",status:"pending"};
  }
  return route.fulfill({ json: { code: 0, message: "ok", data } });
};
await context.route("**/v1/**",apiFixture);
await context.route("**/test-article-cover.svg", route => route.fulfill({
  contentType: "image/svg+xml",
  body: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 480 180">
    <rect width="480" height="180" fill="#efe7d6"/>
    <path d="M0 162L480 176V180H0Z" fill="#364958"/>
    <g fill="#354958" font-family="sans-serif">
      <text x="64" y="83" font-size="29" font-weight="bold">Go Modules</text>
      <text x="66" y="113" font-size="17">模块与版本</text>
    </g>
    <path d="M315 88H350V53H388M350 88V121H388" fill="none" stroke="#ab8652" stroke-width="4"/>
    <g fill="#364958"><rect x="280" y="74" width="46" height="28" rx="4"/>
      <rect x="382" y="39" width="52" height="28" rx="4"/><rect x="382" y="107" width="52" height="28" rx="4"/></g>
  </svg>`,
}));
const page = await context.newPage();
page.on("pageerror", (error) => errors.push(error.message));
async function scrollHeaderTo(position, shown) {
  await page.evaluate((top) => window.scrollTo(0, top), position);
  await page.waitForFunction(([top, visible]) => {
    const rect = document.querySelector(".blog-header").getBoundingClientRect();
    return window.scrollY === top && (visible ? Math.abs(rect.top) < .5 : rect.bottom <= 0);
  }, [position, shown]);
}

async function checkHomeMotion() {
  const verse = page.getByRole("heading", { name: "在文字的星河里，记录生活的光与热", exact: true });
  assert.equal(await verse.count(), 1);
  assert.equal(await page.getByRole("heading", { name: "首页", exact: true }).count(), 0);
  await page.emulateMedia({ reducedMotion: "reduce" });
  const shower = page.locator(".meteor-shower");
  await shower.waitFor({ state: "hidden" });
  await waitForFullVerse();
  assert.equal(await page.locator('.motion-control').count(), 0);
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await checkMeteorFlight();
  await waitForFullVerse();
  await page.waitForFunction(() => !document.querySelector(".verse-ink").textContent);
  await page.waitForFunction(() => document.querySelector(".verse-ink").textContent.length >= 2);
  await scrollHeaderTo(42, true);
  await scrollHeaderTo(240, false);
  assert.equal(await page.getByRole('button', {name:'返回顶部'}).count(), 0);
  await scrollHeaderTo(235, false);
  await scrollHeaderTo(210, true);
  await page.getByRole('button', {name:'返回顶部'}).waitFor();
  await page.getByRole('button', {name:'返回顶部'}).waitFor({state:'hidden',timeout:3000});
  assert.equal(await page.locator('.blog-header.is-solid').count(), 0);
  await scrollHeaderTo(0, true);
}
async function waitForFullVerse() {
  await page.waitForFunction(() => {
    const verse = document.querySelector(".verse-ink");
    return verse.textContent === verse.parentElement.getAttribute("aria-label");
  });
}
async function checkMeteorFlight() {
  const showerLayer = page.locator(".meteor-shower");
  await showerLayer.waitFor({ state: 'visible' });
  const visibleFlight = await showerLayer.evaluate(async (shower) => {
    function sample() {
      return Array.from(shower.children, meteor => {
        const { left, top } = meteor.getBoundingClientRect();
        const visible = left > 0 && left < innerWidth && top > 60 && top < innerHeight && getComputedStyle(meteor).opacity > .55;
        return { left, top, visible };
      });
    }
    let previous = sample();
    for (let attempt = 0; attempt < 12; attempt++) {
      await new Promise(done => setTimeout(done, 160));
      const current = sample();
      if (current.some((end, index) => previous[index].visible && end.visible && end.left < previous[index].left - 2 && end.top > previous[index].top + 1)) return true;
      previous = current;
    }
    return false;
  });
  assert(visibleFlight, "At least one clearly visible meteor should travel southwest in real time");
}
try {
  for (const path of [
    "/",
    "/categories",
    "/tags",
    "/archives",
    "/friends",
    "/about",
    "/messages",
    "/search?q=cloud",
    "/login",
    "/register",
    "/article/1",
    "/missing-page",
  ]) {
    await page.goto(origin + path, { waitUntil: "networkidle" });
    const hero = page.locator(".sky-hero__image");
    if (await hero.count()) {
      await hero.evaluate(async (element) => {
        const url = getComputedStyle(element).backgroundImage.match(/url\("([^"]+)"\)/)?.[1];
        if (!url) throw new Error("Missing backdrop for " + location.pathname);
        const image = new Image();
        image.src = url;
        await image.decode();
      });
    }
    if (path === "/missing-page") await page.getByRole("heading", { name: "找不到这个页面" }).waitFor();
    assert(await page.locator("main").innerText(), "Empty main for " + path);
    assert(
      await page
        .getByRole("navigation", { name: "主要导航", exact: true })
        .getByText("首页", { exact: true })
        .count(),
      "Missing dynamic navigation",
    );
    assert.equal(
      await page.evaluate(
        () => document.documentElement.scrollWidth > innerWidth,
      ),
      false,
      "Desktop horizontal overflow: " + path,
    );
    if (path === "/") {
      await checkHomeMotion();
      assert.equal(await page.getByRole('navigation', { name: '主要导航', exact: true }).getByRole('link', { name: '站外手记' }).getAttribute('href'), 'https://example.org/notes');
      const content = page.getByRole("navigation", {name: "主要导航", exact: true}).getByRole("button", { name: "内容" });
      const tag = page.getByRole("navigation", { name: "主要导航", exact: true }).getByRole("link", { name: "标签", exact: true });
      await content.hover();
      await tag.waitFor();
      await tag.hover();
      await page.screenshot({ path: `${artifacts}/home-content-menu.png` });
      await page.mouse.move(10, 260);
      await tag.waitFor({ state: "hidden" });
      await content.click();
      await tag.waitFor();
      await scrollHeaderTo(200, true);
      await content.press("Escape");
      assert.equal(await content.getAttribute("aria-expanded"), "false");
      await content.press("Enter");
      await tag.waitFor();
      await content.press("Escape");
      await scrollHeaderTo(0, true);
      await page.locator(".home-hero").click({ position: { x: 10, y: 90 } });
      await waitForFullVerse();
    }
    if (["/", "/messages", "/friends"].includes(path))
      await page.screenshot({
        path: `${artifacts}/${path === "/" ? "home" : path.slice(1)}-desktop.png`,
        fullPage: true,
      });
  }
  await page.goto(origin + "/friends#apply", { waitUntil: "networkidle" });
  await page.getByRole("link", {name:/登录后申请友链/}).waitFor();
  assert.equal(await page.getByPlaceholder("你的站点叫什么名字？").count(), 0);
  await page.goto(origin + "/messages", { waitUntil: "networkidle" });
  await page.getByRole("link", {name:/登录后写留言/}).waitFor();
  await page.goto(origin + "/article/1", { waitUntil: "networkidle" });
  await page.getByRole("link", {name:/登录后写评论/}).waitFor();
  await page.getByRole("img", {name:"👏"}).waitFor();
  await page.getByRole("button", {name:/^收藏/}).click();
  await page.getByRole("heading", {name:"登录读者账号"}).waitFor();
  await page.getByRole("link", {name:/注册账号/}).click();
  await page.locator('input[type="email"]').fill(reader.email);
  await page.getByRole("button", {name:"获取验证码"}).click();
  await page.getByRole("alert").getByText("服务暂时不可用，请稍后重试").waitFor();
  assert.equal(await page.locator('input[type="email"]').inputValue(),reader.email);
  await page.getByRole("button", {name:"获取验证码"}).click();
  await page.getByRole("status").getByText("验证码已发送，请查看邮箱。").waitFor();
  await page.getByLabel("用户名", {exact:true}).fill("reader99");
  await page.getByLabel("昵称",{exact:true}).fill("林间读者");
  await page.getByPlaceholder("6 位验证码").fill("123456");
  await page.locator('[autocomplete="new-password"]').fill("Reader123!");
  await page.screenshot({path:artifacts+"/register-desktop.png"});
  await page.getByRole("button", {name:"注册并登录"}).click();
  await page.waitForURL("**/article/1");
  await page.getByRole("button", {name:/^点赞/}).click();
  await page.getByRole("button", {name:"已点赞 1"}).waitFor();
  await page.getByRole("button", {name:/^收藏/}).click();
  const dialog=page.getByRole("dialog");
  assert(await dialog.getByRole("radio", {name:/默认收藏夹/}).isChecked());
  await dialog.getByRole("button", {name:"保存收藏"}).click();
  await dialog.waitFor({state:"hidden"});
  await page.getByRole("button", {name:/^已收藏/}).click();
  await dialog.getByRole("button", {name:/新建收藏夹/}).click();
  await dialog.getByLabel("新收藏夹名称").fill("技术笔记");
  await dialog.getByRole("button", {name:"创建收藏夹"}).click();
  await dialog.getByRole("radio", {name:/技术笔记/}).waitFor();
  assert(await dialog.getByRole("radio", {name:/技术笔记/}).isChecked());
  await dialog.getByRole("button", {name:"保存收藏"}).click();
  await dialog.waitFor({state:"hidden"});
  assert.equal(savedIn,"1");
  await page.goto(origin+"/account", {waitUntil:"networkidle"});
  await page.getByRole("button", {name:"编辑资料"}).click();
  const editor=page.getByRole("form", {name:"编辑个人资料"});
  await editor.getByLabel("昵称", {exact:true}).fill("山窗");
  await editor.getByRole("button", {name:"保存资料"}).click();
  await page.getByRole("button", {name:"账号菜单"}).getByText("山窗",{exact:true}).waitFor();
  await page.reload({waitUntil:"networkidle"});
  await page.locator(".member-card").getByText("山窗", {exact:true}).waitFor();
  await page.getByText("这个收藏夹还没有文章").waitFor();
  await page.getByRole("button", {name:/技术笔记/}).click();
  await page.getByRole("link", {name:/Isolated article fixture/}).waitFor();
  await page.screenshot({path:artifacts+"/account-desktop.png"});
  const move = page.getByRole("button", {name:/移动《Isolated article fixture》/});
  await move.click();
  await page.getByLabel("移至收藏夹").selectOption("0");
  await page.getByRole("button", {name:"确认移动"}).click();
  await page.getByText("这个收藏夹还没有文章").waitFor();
  await page.getByRole("button", {name:/默认收藏夹/}).click();
  await move.click();
  await page.getByLabel("移至收藏夹").selectOption("1");
  await page.getByRole("button", {name:"确认移动"}).click();
  await page.getByText("这个收藏夹还没有文章").waitFor();
  await page.getByRole("button", {name:/技术笔记/}).click();
  await page.getByRole("button", {name:"删除收藏夹"}).click();
  await page.getByRole("button", {name:"确认删除"}).click();
  await page.getByText(/文章已归入默认收藏夹/).waitFor();
  await page.getByRole("button", {name:/技术笔记/}).waitFor({ state: "detached" });
  await page.getByRole("link", {name:/Isolated article fixture/}).click();
  await page.getByRole("button", {name:/^已收藏/}).click();
  await dialog.getByRole("button", {name:"取消收藏"}).click();
  await dialog.waitFor({state:"hidden"});
  assert.equal(savedIn,null);
  await page.goto(origin + "/friends", { waitUntil: "networkidle" });
  await page.getByRole('button', { name: '列表', exact: true }).click();
  await page.locator('.friend-list').getByText('夏末的猫').waitFor();
  await page.reload({ waitUntil: 'networkidle' });
  assert.equal(await page.getByRole('button', { name: '列表', exact: true }).getAttribute('aria-pressed'), 'true');
  await page.getByRole('button', { name: '卡片', exact: true }).click();
  await page.getByRole('button', { name: '前往申请' }).click();
  await page.getByPlaceholder("你的站点叫什么名字？").fill("Browser test");
  await page
    .getByPlaceholder("https://your-blog.com", { exact: true })
    .fill("https://example.test");
  await page
    .getByLabel("站点介绍")
    .fill("Isolated browser form validation");
  await page.getByRole("button", { name: "提交友链申请" }).click();
  await page
    .getByText("申请已提交，等待博主审核。", { exact: true })
    .waitFor();
  await page.goto(origin + "/messages", { waitUntil: "networkidle" });
  assert.equal(await page.getByLabel('留言内容').count(), 0);
  assert(await page.locator('.message-universe canvas').isVisible());
  const writeMessage = page.getByRole("button", { name: "写留言", exact: true });
  const composerBounds = await writeMessage.boundingBox();
  assert(composerBounds.y + composerBounds.height <= page.viewportSize().height, "Writing a message should not require scrolling past the sky");
  const streak = page.locator('.message-meteor').first();
  await streak.getByText('新到的星光').waitFor();
  const start = await streak.boundingBox();
  const firstFrame = await page.locator('.message-universe canvas').evaluate(canvas => canvas.toDataURL());
  await page.waitForFunction(([left, top]) => {
    const current = document.querySelector('.message-meteor').getBoundingClientRect();
    return current.left < left - 8 && current.top > top + 2;
  }, [start.x, start.y]);
  assert.notEqual(await page.locator('.message-universe canvas').evaluate(canvas => canvas.toDataURL()), firstFrame);
  const galaxy = page.locator('.message-universe canvas');
  const bounds = await galaxy.boundingBox();
  const middle = bounds.x + bounds.width / 2;
  const coreThickness = canvas => {
    const sample = document.createElement('canvas');
    sample.width = 24;
    sample.height = 90;
    const brush = sample.getContext('2d');
    brush.drawImage(canvas, canvas.width * .45, 0, canvas.width * .16, canvas.height, 0, 0, 24, 90);
    const pixels = brush.getImageData(0, 0, 24, 90).data;
    let weight = 0, spread = 0;
    for (let offset = 0; offset < pixels.length; offset += 4) {
      const light = (pixels[offset + 3] / 255) ** 2;
      weight += light;
      spread += light * (Math.floor(offset / (4 * sample.width)) - sample.height * .48) ** 2;
    }
    return Math.sqrt(spread / weight);
  };
  await page.mouse.move(middle, bounds.y + bounds.height * .12);
  await page.waitForTimeout(850);
  const edgeOn = await galaxy.evaluate(coreThickness);
  await page.mouse.move(middle, bounds.y + bounds.height * .92);
  await page.waitForTimeout(850);
  assert(await galaxy.evaluate(coreThickness) > edgeOn * 1.20, 'The rendered spiral should open up when the pointer moves down');
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await streak.waitFor({ state: 'hidden' });
  const stillFrame = await galaxy.evaluate(canvas => canvas.toDataURL());
  await page.mouse.move(middle * .4, bounds.y + bounds.height * .2);
  await page.waitForTimeout(100);
  assert.equal(await galaxy.evaluate(canvas => canvas.toDataURL()) === stillFrame, true, 'Reduced motion keeps the galaxy still during pointer movement');
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await page.getByRole("button", { name: "暂停星空动画" }).click();
  const pausedFrame = await galaxy.evaluate(canvas => canvas.toDataURL());
  const pausedPosition = await streak.boundingBox();
  await page.mouse.move(middle, bounds.y + bounds.height * .2);
  await page.waitForTimeout(100);
  assert(await galaxy.evaluate(canvas => canvas.toDataURL()) === pausedFrame);
  assert.deepEqual(await streak.boundingBox(), pausedPosition);
  await page.getByRole("button", { name: "继续星空动画" }).click();
  await page.getByRole('button', { name: '下一页' }).click();
  await page.getByText('前一页的星光').waitFor();
  assert.equal(await page.locator('#guestbook .avatar').first().evaluate(el => getComputedStyle(el).color), 'rgb(93, 76, 150)');
  assert.equal(await streak.locator('span').textContent(), '新到的星光');
  await writeMessage.click();
  await page
    .getByLabel("留言内容", { exact: true })
    .fill("Isolated browser test");
  await page.getByRole("button", { name: "发送留言", exact: true }).click();
  await page
    .getByText("留言已提交，审核通过后公开显示。", { exact: true })
    .waitFor();
  await page.goto(origin + "/article/1", { waitUntil: "networkidle" });
  const progress = page.getByRole('progressbar', { name: '文章阅读进度' });
  assert.equal(await progress.getAttribute('aria-valuenow'), '0');
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await page.waitForFunction(() => document.querySelector('[role="progressbar"]').getAttribute('aria-valuenow') === '100');
  await page.getByRole('button', { name: '写评论' }).click();
  await page.getByLabel('评论内容').fill('文章下的评论');
  await page.getByRole("button", {name:"选择表情"}).click();
  const palette=page.getByRole("group",{name:"表情包"});
  assert.equal(await palette.locator("img").count(),12);
  await page.screenshot({path:artifacts+"/article-comments-desktop.png"});
  await palette.getByRole("button", {name:"鼓掌"}).click();
  assert.equal(await page.getByLabel("评论内容").inputValue(),"文章下的评论👏");
  const comment = page.waitForRequest(req => req.method() === 'POST' && req.url().endsWith('/blog/messages'));
  await page.getByLabel("评论内容", { exact: true }).press("Control+Enter");
  assert.equal((await comment).postDataJSON().articleId, 1);
  await page.getByText('评论已提交，审核通过后公开显示。').waitFor();
  await page
    .getByRole("heading", { name: "Reader heading", exact: true })
    .waitFor();
  assert.equal(
    await page.evaluate(() => window.untrustedArticle),
    undefined,
    "Article HTML was not sanitized",
  );
  await context.route("**/v1/blog/messages", (route) =>
    route.request().method() === "POST"
      ? route.fulfill({
          status: 503,
          json: { code: 503, message: "unavailable" },
        })
      : route.fallback(),
  );
  await page.goto(origin + "/messages", { waitUntil: "networkidle" });
  await page.getByRole('button', { name: '写留言' }).click();
  await page
    .getByLabel("留言内容", { exact: true })
    .fill("Keep this after a failed request");
  await page.getByRole("button", { name: "发送留言", exact: true }).click();
  await page
    .getByRole("alert")
    .getByText("服务暂时不可用，请稍后重试", { exact: true })
    .waitFor();
  assert.equal(
    await page.getByLabel("留言内容", { exact: true }).inputValue(),
    "Keep this after a failed request",
  );
  assert.equal(
    await page
      .getByText("留言已提交，审核通过后公开显示。", {
        exact: true,
      })
      .count(),
    0,
  );
  await page.setViewportSize({ width: 390, height: 844 });
  for (const path of [
    "/",
    "/categories",
    "/friends",
    "/messages",
    "/login",
    "/register",
    "/account",
    "/article/1",
    "/missing-page",
  ]) {
    await page.goto(origin + path, { waitUntil: "networkidle" });
    assert.equal(
      await page.evaluate(
        () => document.documentElement.scrollWidth > innerWidth,
      ),
      false,
      "Mobile horizontal overflow: " + path,
    );
    assert.equal(
      await page
        .locator("input:visible, textarea:visible")
        .evaluateAll((elements) =>
          elements.every((element) => {
            const rect = element.getBoundingClientRect();
            return rect.left >= 0 && rect.right <= innerWidth;
          }),
        ),
      true,
      "Mobile form controls are clipped: " + path,
    );
    await page.getByRole("button", { name: "切换导航", exact: true }).click();
    await page.getByRole("navigation", {name: "移动导航", exact:true}).getByRole("button", {name:"内容"}).click();
    await page
      .getByRole("navigation", { name: "移动导航", exact: true })
      .getByText("分类", { exact: true })
      .waitFor();
    if (path === "/") {
      const toggle = page.getByRole("button", { name: "切换导航" });
      await toggle.press("Escape");
      assert.equal(await toggle.getAttribute("aria-expanded"), "false");
      assert(await toggle.evaluate(button => button === document.activeElement));
      await toggle.click();
      await page.locator(".scroll-down").click({ position: { x: 2, y: 2 } });
      assert.equal(await toggle.getAttribute("aria-expanded"), "false");
      await scrollHeaderTo(0, true);
      await toggle.click();
      await scrollHeaderTo(240, true);
      await page.setViewportSize({ width: 844, height: 390 });
      await page.waitForFunction(() => !document.querySelector("#mobile-navigation"));
      await scrollHeaderTo(360, false);
      await page.setViewportSize({ width: 390, height: 844 });
      await scrollHeaderTo(0, true);
      await checkMeteorFlight();
      await waitForFullVerse();
    } else {
      await page.getByRole("button", { name: "切换导航", exact: true }).click();
    }
    if (["/register","/article/1","/account"].includes(path)) await page.screenshot({path:artifacts+"/"+path.slice(1).replace("/","-")+"-mobile.png"});
    if (["/", "/messages"].includes(path))
      await page.screenshot({
        path: `${artifacts}/${path === "/" ? "home" : "messages"}-mobile.png`,
        fullPage: true,
      });
  }
  assert.deepEqual(errors, []);
  await page.route('**/v1/blog/about', route => route.fulfill({ json: { code: 0, data: { homeVerse: '后端设置的短句', homeAnimation: false } } }));
  await page.goto(origin, { waitUntil: 'networkidle' });
  await page.getByRole('heading', { name: '后端设置的短句' }).waitFor();
  await waitForFullVerse();
  assert.equal(await page.locator('.sky-rain').isVisible(), false);
  await page.route('**/v1/blog/about', route => route.fulfill({ json: { code: 0, data: { homeVerse: '切回博客后继续播放', homeAnimation: true } } }));
  await page.evaluate(() => window.dispatchEvent(new Event('focus')));
  await page.getByRole('heading', { name: '切回博客后继续播放' }).waitFor();
  await checkMeteorFlight();
  await checkReaderLayout({browser,page,apiFixture,artifacts,origin});
  await checkProjects({page,origin});
  customPaths=true;
  signedIn=false;
  await page.goto(origin+"/read/1",{waitUntil:"networkidle"});
  await page.getByRole("button",{name:/^收藏/}).click();
  await page.waitForURL("**/signin?**");
  await page.getByRole("link",{name:/注册账号/}).click();
  await page.waitForURL("**/join?**");
  await page.getByRole("link",{name:/登录 →/}).click();
  await page.getByRole("button",{name:"忘记密码？"}).click();
  await page.locator('input[type="email"]').fill(reader.email);
  await page.getByRole("button",{name:"获取验证码"}).click();
  await page.getByText("如该邮箱已注册，请查看密码重置邮件。").waitFor();
  await page.getByPlaceholder("6 位验证码").fill("789012");
  await page.locator('[autocomplete="new-password"]').fill("Recovered456!");
  await page.getByRole("button",{name:"重置密码",exact:true}).click();
  await page.getByText("密码已重置，请使用新密码登录。").waitFor();
  await page.getByLabel("用户名或邮箱").fill(reader.username);
  await page.locator('[autocomplete="current-password"]').fill("Recovered456!");
  await page.getByRole("button",{name:"登录",exact:true}).click();
  await page.waitForURL("**/read/1");
  signedIn=false;
  await page.goto(origin+"/join",{waitUntil:"networkidle"});
  await page.locator('input[type="email"]').fill(reader.email);
  await page.getByLabel("用户名", {exact:true}).fill("reader99");
  await page.getByLabel("昵称",{exact:true}).fill("林间读者");
  await page.getByPlaceholder("6 位验证码").fill("123456");
  await page.locator('[autocomplete="new-password"]').fill("Reader123!");
  await page.getByRole("button",{name:"注册并登录"}).click();
  await page.waitForURL("**/library");
  savedIn="0";
  await page.reload({waitUntil:"networkidle"});
  await page.getByRole("link",{name:/Isolated article fixture/}).click();
  await page.waitForURL("**/read/1");
  await checkJournalLayout({page, origin, artifacts});
  assert.equal(signedIn, false);
  assert.deepEqual(errors, []);
  console.log(
    "Blog browser checks passed: dynamic page paths, registration and login, folder creation and saved articles, emoji, moderated submissions and responsive layouts",
  );
} finally {
  await browser.close();
  server.closeAllConnections();
  await new Promise((resolve) => server.close(resolve));
}
