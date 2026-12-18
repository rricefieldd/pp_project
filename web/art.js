"use strict";
const el = (id) => document.getElementById(id);
function ctx(c) {
  let g = c.getContext("2d");
  g.imageSmoothingEnabled = false;
  return g;
}
function box(g, x, y, w, h, c) {
  g.fillStyle = c;
  g.fillRect(x, y, w, h);
}
const ink = "#20192f",
  white = "#fffae7",
  gold = "#ffd744",
  red = "#ff454c";
const sprites = {},
  sheets = {};
function tile(name, draw) {
  const c = document.createElement("canvas");
  c.width = c.height = 16;
  let g = ctx(c);
  draw((x, y, w, h, col) => box(g, x, y, w, h, col), g);
  sprites[name] = c;
}
function pixels(name, rows, colors = {}) {
  const pal = {
    k: ink,
    w: white,
    y: gold,
    s: "#a2a3ce",
    v: "#655887",
    o: "#ef811f",
    r: red,
    d: "#ac2444",
    p: "#ffac8f",
    b: "#433861",
    l: "#e4ddfc",
    ...colors,
  };
  tile(name, (r) =>
    rows.forEach((row, y) =>
      [...row].forEach((a, x) => {
        if (pal[a]) r(x, y, 1, 1, pal[a]);
      }),
    ),
  );
}
pixels("hero", [
  ".....kkkkkk.....",
  "...kkwwwwwwkk...",
  "..kwwwwwwwwwwk..",
  ".kwwwwwwwwwwwlk.",
  ".kwwwkkkkkkwwlk.",
  "kwwwkppppppkwllk",
  "kwwkwwwwwwwwkslk",
  "klwkwwkkwwkkkslk",
  ".klkwwkkwwkkklk.",
  "..kkppwwwwppkk..",
  "...krrrrrrrdkkk.",
  "..kwkdddddkkrrk.",
  "..klkwlllwkkdkk.",
  "...kkwwkwwkkk...",
  "...kbbkkkbbk....",
  "...kkkk.kkkk....",
]);
pixels("foe", [
  "................",
  "..kk........kk..",
  "..kwk......kwk..",
  ".kkwykkkkkkywk..",
  ".krrrppprrrrrkk.",
  "krrpprrrrrrrrrdk",
  "krkrrrrrrrrrrkrk",
  "krrkkrrrrrrkkrdk",
  "krwwkkrddrkkwwdk",
  "krwwwkrrrrkwwwdk",
  "kdrrrddddddrrrdk",
  ".kddrkwkkwkrddk.",
  "..kddkkkkkkddk..",
  "..kbbkkkkkkbbk..",
  ".kkkkk....kkkkk.",
  "................",
]);
pixels(
  "gold",
  [
    "................",
    "......kkkk......",
    "....kkyyyykk....",
    "...kyywwyyook...",
    "...kywyyyyyok...",
    "..kywyyoyyyozk..",
    "..kywyowyoyozk..",
    "..kyyyowyoyozk..",
    "..kyyyowyoyozk..",
    "..kyyyoyyoyozk..",
    "..koyyyoyyyook..",
    "...koyyyyyook...",
    "...kkooyyookk...",
    "....kkzzzzkk....",
    "......kkkk......",
    "................",
  ],
  { z: "#a5522c" },
);
pixels("bomb", [
  "...........y..y.",
  ".........y.yyyo.",
  "..........oywyy.",
  "........kkkoyoo.",
  "......kksskk.oy.",
  "....kkbbbbkk....",
  "...kssvvbbbbk...",
  "..kswsvvbbbbbk..",
  "..kswvvbbbbbkk..",
  ".kbvvbbbbbbbkkk.",
  ".kbbbbbbbbbbkkk.",
  ".kbbbbbbbbbkkvk.",
  "..kbbbbbbkkksk..",
  "..kkbbbkkkkkvk..",
  "....kkvvvsskk...",
  "......kkkkk.....",
]);
pixels("love", [
  "................",
  "................",
  "..kkkk....kkkk..",
  ".kppprk..kprrrk.",
  "kpwwprrkkrrrrrdk",
  "kpwrrrrrrrrrrrdk",
  "kprrrrrrrrrrrddk",
  "krrrrrrrrrrrrddk",
  ".krrrrrrrrrrddk.",
  "..krrrrrrrrddk..",
  "...krrrrrrddk...",
  "....krrrrddk....",
  ".....krrddk.....",
  "......kddk......",
  ".......kk.......",
]);
pixels("cup", [
  "................",
  "...kkkkkkkkkk...",
  "...kywwyyyyok...",
  ".kkywyyyyyyookk.",
  "kyykyyyyyyyokyyk",
  "ky.kyyyyyyyok.oy",
  "ko.kyyyyyyyok.oy",
  ".kooyyyyyyooooo.",
  "...koyyyyook....",
  "....kkoookk.....",
  "......kyok......",
  "......kyok......",
  "....kkkyokkk....",
  "...kyyyyyyyok...",
  "...kkkkkkkkkk...",
]);
pixels("pause", [
  "",
  "",
  "",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
  "...wwww..wwww",
]);
pixels("reset", [
  "",
  "",
  "......wwwwww",
  "....wwwwwwwww",
  "..w.www....www",
  "..wwww......ww",
  "..wwwww......ww",
  "..wwwwww.....ww",
  ".............ww",
  ".............ww",
  "...ww.......ww",
  "...www.....www",
  "....wwwwwwwww",
  "......wwwww",
]);
for (let n = 0; n < 4; n++)
  tile("grass" + n, (r) => {
    r(0, 0, 16, 16, n % 2 ? "#5abb83" : "#63c48a");
    const x = [3, 11, 8, 2][n],
      y = [12, 5, 11, 4][n];
    r(x, y, 3, 1, "#48aa76");
    r(x + 1, y - 1, 1, 1, "#48aa76");
    r(x + 2, y - 2, 1, 1, "#94d981");
    if (n === 2) r(3, 3, 2, 1, "#90d784");
  });
for (let n = 0; n < 2; n++)
  tile("stone" + n, (r) => {
    r(0, 0, 16, 16, "#272441");
    r(1, 1, 14, 14, "#49456a");
    r(1, 1, 14, 11, "#817da3");
    r(2, 1, 12, 1, "#bbb2d3");
    r(1, 2, 1, 9, "#a49fc5");
    r(14, 2, 1, 10, "#656389");
    r(2, 12, 12, 1, "#363253");
    r(2, 2, 3, 1, "#9b93bd");
    r(12, 10, 2, 2, "#777193");
    r(4, 13, 6, 1, "#544f78");
    if (n) {
      r(3, 3, 10, 7, "#57547d");
      r(4, 4, 8, 6, "#757398");
      r(6, 5, 4, 4, "#423952");
      r(6, 5, 4, 2, "#ffb643");
    } else {
      r(4, 6, 2, 1, "#8e8ab3");
      r(11, 8, 1, 1, "#696586");
    }
  });
tile("brick", (r) => {
  r(0, 0, 16, 16, "#582e42");
  for (let y = 0; y < 15; y += 5)
    for (let x = y === 5 ? -4 : 0; x < 16; x += 8) {
      r(x + 1, y + 1, 7, 4, "#c24e37");
      r(x + 1, y + 1, 7, 3, "#ec7744");
      r(x + 1, y + 1, 7, 1, "#ffb466");
      r(x + 1, y + 1, 1, 3, "#ff9651");
      r(x + 6, y + 3, 2, 1, "#dc623c");
    }
});
tile("fire", (r) => {
  for (let [n, color] of [
    [15, red],
    [13, "#ff9416"],
    [10, gold],
    [7, white],
  ]) {
    let a = Math.floor((16 - n) / 2);
    r(a, a + 2, n, n - 4, color);
    r(a + 2, a, n - 4, n, color);
  }
});
function draw(
  g,
  name,
  x,
  y,
  size = 16,
  frame = 0,
  fallback = name,
  flip = false,
) {
  const sheet = sheets[name],
    img = sheet || sprites[fallback];
  const sx = sheet ? (Math.floor(frame) % (img.width / 16)) * 16 : 0;
  if (flip) {
    g.save();
    g.translate(x + size, y);
    g.scale(-1, 1);
    x = y = 0;
  }
  g.drawImage(img, sx, 0, 16, 16, x, y, size, size);
  if (flip) g.restore();
}
function icon(selector, name) {
  let g = ctx(document.querySelector(selector));
  g.clearRect(0, 0, 16, 16);
  draw(g, name, 0, 0);
}
function logo() {
  const g = ctx(el("logo"));
  draw(g, "bomb", 0, 0, 23);
  const letters = {
    В: [30, 17, 17, 30, 17, 17, 30],
    З: [30, 1, 1, 14, 1, 1, 30],
    О: [14, 17, 17, 17, 17, 17, 14],
    Р: [30, 17, 17, 30, 16, 16, 16],
    И: [17, 17, 19, 21, 25, 17, 17],
    Э: [14, 17, 1, 15, 1, 17, 14],
    Т: [31, 4, 4, 4, 4, 4, 4],
    "!": [6, 6, 6, 6, 6, 0, 6],
  };
  for (let pass = 0; pass < 3; pass++) {
    let x = 26;
    for (const ch of "ВЗОРВИ ЭТО!") {
      if (ch === " ") {
        x += 8;
        continue;
      }
      letters[ch].forEach((row, y) => {
        for (let b = 0; b < 5; b++)
          if (row & (16 >> b)) {
            const a = x + 2 * b,
              h = 3 + y * 2;
            if (!pass) box(g, a - 1, h - 1, 4, 7, "#0e0a1c");
            else if (pass === 1)
              box(g, a, h + 2, 2, 3, x < 98 ? "#79559a" : "#d34430");
            else
              box(
                g,
                a,
                h,
                2,
                2,
                x < 98
                  ? y < 5
                    ? "#fff9e8"
                    : "#e0cdfd"
                  : y < 5
                    ? "#ffdc53"
                    : "#ff9b35",
              );
          }
      });
      x += 12;
    }
  }
}
logo();
icon("#ranking canvas", "cup");
icon("#pause canvas", "pause");
icon("#reset canvas", "reset");
icon("#drop canvas", "bomb");
icon("#coin", "gold");
icon("#enemy", "foe");
