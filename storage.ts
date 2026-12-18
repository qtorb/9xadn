let db: IDBDatabase;
export async function openDB() {
  const req = indexedDB.open("individu", 1);
  req.onupgradeneeded = () => req.result.createObjectStore("local");
  db = await new Promise<IDBDatabase>((ok, fail) => {
    req.onsuccess = () => ok(req.result);
    req.onerror = fail;
  });
  return new Promise<string | undefined>((ok, fail) => {
    const r = db.transaction("local").objectStore("local").get("life");
    r.onsuccess = () => ok(r.result);
    r.onerror = fail;
  });
}
export function write(previous: string | undefined, next?: string) {
  return new Promise<void>((ok, fail) => {
    const tx = db.transaction("local", "readwrite"),
      store = tx.objectStore("local"),
      r = store.get("life");
    r.onsuccess = () => {
      if (r.result !== previous) tx.abort();
      else if (next) store.put(next, "life");
      else store.delete("life");
    };
    tx.oncomplete = () => ok();
    tx.onabort = fail;
  });
}
const magic = new TextEncoder().encode("9X01");
async function key(pass: string, salt: Uint8Array<ArrayBuffer>) {
  if (pass.length < 12) throw Error();
  const secret = await crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(pass),
    "PBKDF2",
    false,
    ["deriveKey"],
  );
  return crypto.subtle.deriveKey(
    { name: "PBKDF2", iterations: 600000, hash: "SHA-256", salt },
    secret,
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt", "decrypt"],
  );
}
export function download(blob: Blob, name: string) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 30000);
}
export async function backup(pass: string, raw: string) {
  const salt = crypto.getRandomValues(new Uint8Array(16)),
    iv = crypto.getRandomValues(new Uint8Array(12));
  const data = await crypto.subtle.encrypt(
    { name: "AES-GCM", iv },
    await key(pass, salt),
    new TextEncoder().encode(raw),
  );
  download(new Blob([magic, salt, iv, data]), "individu.9x");
}
export async function restore(pass: string, file: File) {
  if (file.size > 1000048) throw Error();
  const b = new Uint8Array(await file.arrayBuffer());
  if (!magic.every((v, i) => v === b[i])) throw Error();
  return new TextDecoder("utf8", { fatal: true }).decode(
    await crypto.subtle.decrypt(
      { name: "AES-GCM", iv: b.slice(20, 32) },
      await key(pass, b.slice(4, 20)),
      b.slice(32),
    ),
  );
}
