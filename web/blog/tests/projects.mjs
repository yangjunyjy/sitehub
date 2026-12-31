import assert from "node:assert/strict";

export async function checkProjects({ page, origin }) {
  const viewport = page.viewportSize();
  const item = {
    slug: "go", title: "写一个搜索工具", summary: "从分词开始", category: "自定义分类",
    status: "维护中", tags: ["Go"], articleCount: "2", stageCount: "2", progress: "82",
    featured: true, repoUrl: "https://example.org/go", demoUrl: "javascript:alert(1)",
  };
  const stages = [
    { id: "1", title: "准备", articles: [{ id: "1", title: "分词", required: true, readingTime: "6" }] },
    { id: "2", title: "实现", articles: [{ id: "2", title: "建立索引", readingTime: "9" }] },
  ];
  let query;
  const endpoint = /\/v1\/blog\/projects(?:\/detail)?\?/;
  await page.route(endpoint, (route) => {
    const url = new URL(route.request().url());
    if (url.pathname.endsWith("/detail")) {
      if (url.searchParams.get("slug") !== item.slug)
        return route.fulfill({ status: 404, json: { code: 404, message: "专栏不存在或未发布" } });
      return route.fulfill({ json: { code: 0, data: { ...item, stages } } });
    }
    query = url.searchParams;
    const empty = query.get("keyword") === "空";
    const second = query.get("page") === "2";
    return route.fulfill({ json: { code: 0, data: {
      categories: [{ name: item.category, count: "11" }], tags: item.tags,
      total: empty ? "0" : "11",
      items: empty ? [] : second ? [{ ...item, title: "第二页" }] : [item],
    } } });
  });

  await page.setViewportSize({ width: 360, height: 780 });
  await page.goto(origin + "/projects");
  await page.getByRole("heading", { name: item.title }).waitFor();
  const loadedImage = (selector) => page.locator(selector).evaluate(async img => {
    await img.decode();
    return img.currentSrc;
  });
  const backdrop = await loadedImage(".project-hero .landscape");
  assert.equal(new URL(backdrop).origin, origin);
  const fallback = await loadedImage(".feature .cover img");
  assert.equal(new URL(fallback).origin, origin);
  assert.notEqual(fallback, backdrop);
  // Use a known local asset to exercise the author-supplied cover on both pages.
  item.cover = fallback + "?author-cover";
  await page.getByRole("combobox", { name: "专栏分类" }).selectOption(item.category);
  await page.getByRole("button", { name: "筛选", exact: true }).click();
  await page.getByLabel("技术标签").selectOption("Go");
  await page.getByLabel("项目状态").selectOption("维护中");
  await page.getByLabel("排序方式").selectOption("latest");
  await page.getByLabel("搜索专栏").fill("索引");
  await page.waitForURL(url => url.searchParams.get("q") === "索引");
  await page.getByRole("button", { name: "下一页", exact: true }).click();
  await page.getByRole("heading", { name: "第二页" }).waitFor();
  await page.reload();
  await page.getByRole("heading", { name: "第二页" }).waitFor();
  assert.deepEqual(Object.fromEntries(query), {
    category: item.category, tag: "Go", status: "维护中", sort: "latest", keyword: "索引", page: "2", pageSize: "10",
  });
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
  await page.getByLabel("搜索专栏").fill("空");
  await page.getByText("没有找到匹配的专栏").waitFor();
  await page.getByRole("button", { name: "清空筛选" }).click();
  await page.locator(".feature").waitFor();
  assert.equal(await loadedImage(".feature .cover img"), item.cover);
  await page.getByRole("heading", { name: item.title }).click();
  await page.getByText("必读", { exact: true }).waitFor();
  const detailBackdrop = await loadedImage(".project-hero .landscape");
  assert.equal(new URL(detailBackdrop).origin, origin);
  assert.notEqual(detailBackdrop, backdrop);
  assert.equal(await loadedImage(".project-hero .cover"), item.cover);
  assert.equal(await page.getByRole("link", { name: /在线演示/ }).count(), 0);
  assert.equal(await page.getByRole("link", { name: /代码仓库/ }).getAttribute("href"), item.repoUrl);
  assert.equal(await page.locator('link[rel="canonical"]').getAttribute("href"), origin + "/projects/go");
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
  await page.getByRole("link", { name: "开始阅读" }).click();
  await page.getByRole("navigation", { name: "专栏阅读位置" }).waitFor();
  assert.equal(await page.locator('link[rel="canonical"]').getAttribute("href"), origin + "/article/1");
  const key = "sitehub:project:go:read";
  assert.equal(await page.evaluate(key => localStorage.getItem(key), key), null);
  const pager = page.getByRole("navigation", { name: "专栏文章切换" });
  await pager.scrollIntoViewIfNeeded();
  await page.waitForFunction(key => localStorage.getItem(key) === '["1"]', key);
  await pager.getByRole("link", { name: /下一篇/ }).click();
  await page.waitForURL("**/article/2?project=go");
  const context = page.getByRole("navigation", { name: "专栏阅读位置" });
  await context.getByText("第 2 / 2 篇").waitFor();
  // Clicking the footer would scroll to the end of article two and mark it read.
  await context.getByRole("link", { name: /写一个搜索工具/ }).click();
  await page.getByText("本机已读 1 / 2 篇").waitFor();
  assert.equal(await page.getByRole("link", { name: "继续阅读" }).getAttribute("href"), "/article/2?project=go");
  await page.goto(origin + "/projects/withdrawn", { waitUntil: "networkidle" });
  await page.getByRole("heading", { name: "找不到这个专栏" }).waitFor();
  assert.equal(await page.locator('link[rel="canonical"]').count(), 0);
  await page.goto(origin + "/article/1?project=withdrawn", { waitUntil: "networkidle" });
  assert(await page.locator(".article-body").isVisible());
  assert.equal(await page.getByRole("navigation", { name: "专栏阅读位置" }).count(), 0);
  await page.unroute(endpoint);
  await page.setViewportSize(viewport);
}
