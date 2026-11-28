// The web UI's service worker (sb-ask(3), On your phone; SB-6405). It keeps only the app's
// own files, so the app opens fast and installs to a phone's home screen. It never keeps an
// answer, a document or anything else the cell's API returns: /v1, /chat, /hooks, /scim and
// /login always go to the network, and only GET requests for the app's files are cached.
const CACHE = "sb-app-v1";
const NEVER = ["/v1/", "/chat/", "/hooks/", "/scim/", "/login", "/logout", "/oidc/", "/metrics", "/share"];

self.addEventListener("install", (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(["/", "/manifest.json"])).then(() => self.skipWaiting()));
});

self.addEventListener("activate", (e) => {
  e.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  );
});

// appFile says a request is one of the app's own files: a GET on this origin that isn't the API.
function appFile(req) {
  const u = new URL(req.url);
  return req.method === "GET" && u.origin === self.location.origin && !NEVER.some((p) => u.pathname.startsWith(p));
}

self.addEventListener("fetch", (e) => {
  if (!appFile(e.request)) return; // the network, never the cache
  const u = new URL(e.request.url);
  if (u.pathname.startsWith("/assets/")) {
    // Hashed names never change: cache first.
    e.respondWith(
      caches.match(e.request).then(
        (hit) =>
          hit ||
          fetch(e.request).then((res) => {
            if (res.ok && res.type === "basic") {
              const copy = res.clone();
              caches.open(CACHE).then((c) => c.put(e.request, copy));
            }
            return res;
          }),
      ),
    );
    return;
  }
  // The page itself: the network first, the cached shell when offline.
  e.respondWith(fetch(e.request).catch(() => caches.match("/")));
});
