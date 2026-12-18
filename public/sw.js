const key = "individu-v2";
self.oninstall = (e) =>
  e.waitUntil(
    caches
      .open(key)
      .then((c) =>
        c.addAll([
          "./",
          "index.html",
          "core.wasm",
          "wasm_exec.js",
          "style.css",
          "app.js",
          "manifest.webmanifest",
          "icon.svg",
        ]),
      ),
  );
self.onfetch = (e) =>
  e.respondWith(
    caches
      .open(key)
      .then(async (c) => (await c.match(e.request)) || Response.error()),
  );
