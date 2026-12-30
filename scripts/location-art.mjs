import fs from "node:fs";
import path from "node:path";
import pngjs from "pngjs";

// WeChat native map markers need a local bitmap. Rasterize the same teardrop as the entry illustration.
export function locationArt(dir, c) {
  const pin = `<ellipse rx="17" ry="6" fill="${c.primary}" opacity=".17"/><path d="M0 0C-2-2-21-21-21-34A21 21 0 0 1 21-34C21-21 2-2 0 0" fill="${c.accent}" stroke="${c.white}" stroke-width="2.6"/><circle cy="-34" r="8" fill="${c.white}"/>`;
  const art = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 148 102">
  <defs><clipPath id="paper"><path d="M6 40 50 23 92 39 129 23 145 78 97 94 52 78 1 96Z"/></clipPath></defs>
  <g clip-path="url(#paper)">
    <rect width="148" height="102" fill="${c.mapPaper}"/>
    <path fill="${c.mapFold}" d="M50 22l42 15 5 60-45-17z"/>
    <path fill="${c.mapPark}" d="M0 56l31-10 8 24-36 15zm112-26 29-9 5 34-17 7z"/>
    <path stroke="${c.white}" stroke-width="5" fill="none" d="M0 81l50-31 46 22 50-21M28 23l19 75m26-77L59 95m40-71 22 74"/>
    <path d="M20 75Q49 41 66 63T107 53" stroke="${c.primary}" stroke-dasharray="3 4" stroke-linecap="round" stroke-width="2.5" fill="none"/>
    <circle cx="19" cy="76" r="5" fill="${c.primary}" stroke="${c.white}" stroke-width="2"/>
  </g><g transform="translate(103 60)">${pin}</g></svg>`;
  fs.writeFileSync(path.join(dir, "map-entry.svg"), art);
  const image = new pngjs.PNG({width: 144, height: 180});
  const ink = Buffer.from(c.accent.slice(1), "hex");
  const edge = Buffer.from(c.white.slice(1), "hex");
  for (let i = 0; i < image.width * image.height; i++) {
    const x = Math.abs((i % image.width + .5) / 3 - 24);
    const y = (Math.floor(i / image.width) + .5) / 3 - 24;
    const r = Math.hypot(x,y);
    const width = y < 0 ? Math.sqrt(Math.max(0, 21 ** 2 - y ** 2)) : 21 * (1 - (y / 34) ** 1.65);
    if (y < -23 || y > 35 || x > width + 1.5 || (y < 0 && r > 22.5)) continue;
    (r < 8 || x > width - 1 || (y < 0 && r > 20) ? edge : ink).copy(image.data, i * 4);
    image.data[i * 4 + 3] = 255;
  }
  fs.writeFileSync(path.join(dir, "map-pin.png"), pngjs.PNG.sync.write(image));
}
