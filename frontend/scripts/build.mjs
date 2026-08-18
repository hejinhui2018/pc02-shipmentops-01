import { mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const src = join(root, "src");
const dist = join(root, "dist");

async function read(name) {
  return readFile(join(src, name), "utf8");
}

async function main() {
  const [html, css, js] = await Promise.all([
    read("index.html"),
    read("styles.css"),
    read("app.js"),
  ]);
  if (!html.includes("shipmentops-root")) {
    throw new Error("index.html missing root container");
  }
  if (!js.includes("/api/dashboard")) {
    throw new Error("app.js must load dashboard API");
  }
  await mkdir(dist, { recursive: true });
  await writeFile(join(dist, "index.html"), html.replace("</head>", `<style>${css}</style></head>`), "utf8");
  await writeFile(join(dist, "app.js"), js, "utf8");
  const meta = {
    builtAt: new Date().toISOString(),
    assets: ["index.html", "app.js"],
  };
  await writeFile(join(dist, "build-meta.json"), JSON.stringify(meta, null, 2), "utf8");
  console.log(`built shipmentops frontend into ${dist}`);
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
