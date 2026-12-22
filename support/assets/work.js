/* The form's silent computation, in a worker so that the page stays quick while the visitor types.
   For each part i it finds a number n so that SHA-256("nonce:i:n") begins with the asked number of zero
   bits (ticket.go checks the same). It sends nothing and reads nothing but its message. */
'use strict';
var K = new Uint32Array(64), H = new Uint32Array(8), W = new Uint32Array(64), block = new Uint8Array(64);

/* The constants of SHA-256: the first 32 bits of the fractions of the cube and square roots of the first primes. */
(function () {
  var frac = function (x) { return ((x - Math.floor(x)) * 4294967296) >>> 0; };
  for (var n = 2, i = 0; i < 64; n++) {
    for (var d = 2; d * d <= n && n % d; d++);
    if (d * d <= n) continue;
    if (i < 8) H[i] = frac(Math.sqrt(n));
    K[i++] = frac(Math.cbrt(n));
  }
})();

/* The first 32 bits of the SHA-256 of the one prepared block. */
function firstWord() {
  var i, t1, t2, x, y;
  for (i = 0; i < 16; i++) W[i] = block[4 * i] << 24 | block[4 * i + 1] << 16 | block[4 * i + 2] << 8 | block[4 * i + 3];
  for (; i < 64; i++) {
    x = W[i - 15]; y = W[i - 2];
    W[i] = W[i - 16] + W[i - 7] + ((x >>> 7 | x << 25) ^ (x >>> 18 | x << 14) ^ x >>> 3) +
      ((y >>> 17 | y << 15) ^ (y >>> 19 | y << 13) ^ y >>> 10);
  }
  var a = H[0] | 0, b = H[1] | 0, c = H[2] | 0, d = H[3] | 0, e = H[4] | 0, f = H[5] | 0, g = H[6] | 0, h = H[7] | 0;
  for (i = 0; i < 64; i++) {
    t1 = h + ((e >>> 6 | e << 26) ^ (e >>> 11 | e << 21) ^ (e >>> 25 | e << 7)) + (e & f ^ ~e & g) + K[i] + W[i] | 0;
    t2 = ((a >>> 2 | a << 30) ^ (a >>> 13 | a << 19) ^ (a >>> 22 | a << 10)) + (a & b ^ a & c ^ b & c) | 0;
    h = g; g = f; f = e; e = d + t1 | 0; d = c; c = b; b = a; a = t1 + t2 | 0;
  }
  return a + H[0] >>> 0;
}

function solve(nonce, part, bits) {
  var prefix = nonce + ':' + part + ':', limit = Math.pow(2, 32 - bits);
  for (var n = 0; ; n++) {
    var text = prefix + n, len = text.length;   /* ASCII, at most 40 letters: always one block */
    block.fill(0);
    for (var i = 0; i < len; i++) block[i] = text.charCodeAt(i);
    block[len] = 0x80;
    block[62] = len * 8 >>> 8;
    block[63] = len * 8 & 255;
    if (firstWord() < limit) return n;
  }
}

self.onmessage = function (e) {
  var out = [];
  for (var i = 0; i < e.data.parts; i++) out.push(solve(e.data.nonce, i, e.data.bits));
  self.postMessage(out.join(','));
};
