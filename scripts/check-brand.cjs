// Run against the H5 development server or a locally served production build.
const { chromium } = require(process.env.JUSHE_PLAYWRIGHT_PATH || "playwright");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const base = process.env.JUSHE_BASE_URL || "http://127.0.0.1:5173/";
const pages = [
  ["index", "entry", "ivory", "局社"],
  ["login", "login", "blue", "微信登录"],
];

(async () => {
  for (const [, , variant] of pages) {
    const file = "wordmark-" + variant + ".png";
    assert.deepEqual(fs.readFileSync("src/static/brand/jushe-" + file), fs.readFileSync("docs/brand/jushe/" + file));
  }
  const browser = await chromium.launch();
  try {
    for (const [width, height] of [[320, 600], [393, 852], [1200, 900]]) {
      const page = await browser.newPage({ viewport: { width, height } });
      const errors = [];
      page.on("pageerror", error => errors.push(error.message));
      for (const [route, prefix, variant, title] of pages) {
        await page.goto(new URL("/#/pages/" + route + "/index", base).href, { waitUntil: "networkidle" });
        assert.equal(await page.title(), title);
        const logo = page.locator("." + prefix + "-brand__logo:visible");
        assert.equal(await logo.getAttribute("aria-label"), "局社");
        assert(await logo.evaluate((el, file) => Array.from(el.querySelectorAll("img"))
          .some(img => img.src.endsWith(file) && img.naturalWidth > 0), "/jushe-wordmark-" + variant + ".png"));
        const tagline = page.locator("." + prefix + "-brand__tagline:visible");
        assert.equal(await tagline.innerText(), "有趣的人，自成一局");
        const rect = await tagline.boundingBox();
        const image = await logo.boundingBox();
        assert(rect.x >= 0 && rect.x + rect.width <= width && rect.y >= image.y + image.height - 1);
        assert(await tagline.evaluate(el => el.offsetHeight <= Math.ceil(parseFloat(getComputedStyle(el).lineHeight))));
      }
      assert.deepEqual(errors, []);
      console.log(width + "px: home and login branding passed");
      await page.close();
    }
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
