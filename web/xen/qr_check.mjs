// Checks qr.mjs against a reference: for each text, the side and the SHA-256
// of the modules that the Python library qrcode 8 gives for the same text
// (byte mode, level M, the mask it chooses). Run: node web/xen/qr_check.mjs
import { createHash } from 'node:crypto';
import { qr } from './qr.mjs';

const VECTORS = [
 [
  "a",
  21,
  "2e7add7dfd3288d4ed23295399f43abf38be57f9a3df265ce870eb6fa468237e"
 ],
 [
  "otpauth://totp/9xADN:nom%40example.org?secret=JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP&issuer=9xADN&algorithm=SHA1&digits=6&period=30",
  49,
  "91d532b57523c9d642b7a6021ccfed637241111c3039c1380c1398068ea847b8"
 ],
 [
  "xxxxxxxxxxxxxx",
  21,
  "759a539d1bf7615205e1a93849e632b7366078220758ac8415423242de5f454d"
 ],
 [
  "xxxxxxxxxxxxxxx",
  25,
  "57ca9909926a18667eb9d416f07f747d86a853433ad3d22f276ba684a58369c0"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxx",
  25,
  "08ea762643d0039fd64a43ff571e49be7fff3abe515a4a45a89eb97b3897e83b"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxx",
  29,
  "34a38e49a5029ff1e292bad0385d95eadb9c1c55b8c2f4597af0018c1a1e149a"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  29,
  "c711766f4553907f07f4f08d2ffe761d9cfe2119eea73b2bcd621e5fc0e5b993"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  33,
  "a0fafc7a0fe70627649faa2b1e3d8df0be681cc5819b0400a2aa8ebd71aa79ee"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  33,
  "6224a6f3a0bbc68bf1f11309238651e9ef17e8fe344d97b66bee65b9b59d04bb"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  37,
  "952bd67e6a9b1f11681ae16d531d53e6da4c07736774af4db06493f6e2124096"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  37,
  "828d6d94d58d40c1ae8210987a7a1ab106fefb7b2a24eb144fd59c5d6fdad37b"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  41,
  "477466b87bacbbdd3c937adbaa6d3b106976d862d992d3c4967fcd697c0d4a0a"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  41,
  "7c10b09ae528505dc913009ca42f0eafedf2129151607b984f7a08e1ff9c1ffc"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  45,
  "532eaa2c1b847631382e27c3de153776e74ab2593ff482db6bbe6c7851f2d7b9"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  45,
  "39fabad74b9daebadbedcc7a7fe0cab84625a14627e0c779522e63a26538d223"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  49,
  "52b1e1c88bbcd999457f201e40861c5593b0ec1e6d6c778bf0e1adaeea639c13"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  49,
  "9136eafad1d668c13eceba75c9717e00424bb6409d69d7f95ac934bafa083e38"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  53,
  "e08061daaf79b89c3d7d7f746b3e9684a27826eded84a9bc47cce1bf8a99ea35"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  53,
  "81d47104c29942ba3da743c85bfe28ff6792290d30b3c455e1f214a88b473029"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  57,
  "a23752d816217a7166eec54bc8e2e6e6fdb8061a8bc9965d009e4366f4dff211"
 ],
 [
  "ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€ç·€",
  57,
  "d26fcb2540b4a4d2029b53f345739e74a4dbdb1b4da03eed9c1eae9e74d98dff"
 ],
 [
  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  57,
  "f673820bb5ccd3f0f6035d879c98fa30d6d1f03153cace0b9a23da4e0a681a53"
 ]
];

let bad = 0;
for (const [text, n, hash] of VECTORS) {
  const q = qr(text);
  const h = createHash('sha256').update(Array.from(q.m).join('')).digest('hex');
  if (q.n !== n || h !== hash) { bad++; console.error('differs:', text.length, 'bytes'); }
}
let llarg = false;
try { qr('x'.repeat(214)); } catch (e) { llarg = true; }
if (!llarg) { bad++; console.error('a text over the limit was accepted'); }
if (bad) process.exit(1);
console.log(`qr: ${VECTORS.length} vectors passed`);
