const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");
function setup() {
  const sheets = {
    player_idle: { width: 64 },
    player_left: { width: 64 },
    player_up: { width: 64 },
    player_down: { width: 64 },
    bomb: { width: 192 },
  };
  const sandbox = vm.createContext({ sheets });
  for (const file of ["animation", "import"])
    vm.runInContext(
      fs.readFileSync(path.join(__dirname, "../web", file + ".js"), "utf8"),
      sandbox,
    );
  return sandbox;
}
test("walk, reflection, idle facing", () => {
  const s = setup();
  for (const [index, Dir] of ["down", "right", "up", "left"].entries()) {
    const Hero = { X: 1, Y: 1, ID: 0, Dir };
    const next = { Hero, Enemies: [] };
    s.advanceSprites(null, next);
    assert.equal(s.actorPose(Hero).frame, index);
    s.advanceSprites({ Hero: { ...Hero, X: 0 }, Enemies: [] }, next);
    const p = s.actorPose(Hero);
    assert.equal(p.key, Dir === "right" ? "player_left" : "player_" + Dir);
    assert.equal(p.flip, Dir === "right");
    vm.runInContext("sceneTime+=200", s);
    assert.equal(s.actorPose(Hero).key, "player_idle");
    assert.equal(s.actorPose(Hero).x, 40);
  }
});
test("fuse, detonation, separate explosion", () => {
  const s = setup();
  assert.equal(s.bombFrame(17), 0);
  assert.equal(s.bombFrame(1), 6);
  assert.deepEqual(
    [0, 64, 128, 192, 256, 319].map((t) => s.blastPose(t).frame),
    [7, 8, 9, 10, 11, 11],
  );
  s.sheets.explosion = { width: 48 };
  assert.equal(s.bombFrame(1), 11);
  assert.equal(s.blastPose(319).key, "explosion");
  assert.equal(s.blastPose(319).frame, 2);
});
test("PNG filename identification", () => {
  const s = setup();
  assert.equal(s.detectRole("игрок - влево.png", 64), "player_left");
  assert.equal(s.detectRole("Бомба.png", 192), "bomb");
  assert.equal(s.detectRole("враг.png", 48), "enemy");
  assert.equal(s.detectRole("Стена нерушимая угол.png", 16), "corner");
  assert.equal(s.detectRole("монетка.png", 64), "coin");
  assert.equal(s.detectRole("player_idle.png", 64), "player_idle");
});
test("13-frame bomb strip and collapsing wall", () => {
  const s = setup();
  s.sheets.bomb = { width: 208 };
  s.sheets.breakable = { width: 48 };
  assert.deepEqual(
    Array.from({ length: 7 }, (_, i) =>
      s.bombFrame([17, 15, 12, 10, 7, 5, 2][i]),
    ),
    [0, 1, 2, 3, 4, 5, 6],
  );
  assert.deepEqual(
    [0, 54, 107, 160, 214, 267].map((t) => s.blastPose(t).frame),
    [7, 8, 9, 10, 11, 12],
  );
  const before = { Rows: ["#+.++"] },
    after = {
      Rows: ["#...+"],
      Fire: [
        { X: 1, Y: 0 },
        { X: 1, Y: 0 },
        { X: 3, Y: 0 },
      ],
    };
  assert.deepEqual(
    Array.from(s.collectRubble(before, after, 12), (p) => p.x),
    [1, 3],
  );
  assert.deepEqual(
    [0, 319, 320, 414, 415, 509, 510].map((t) => s.rubbleFrame(t)),
    [0, 0, 1, 1, 2, 2, 0],
  );
});
test("packaged PNGs and client assets agree", () => {
  const data = { window: {} };
  vm.runInNewContext(
    fs.readFileSync(path.join(__dirname, "../web/files.js"), "utf8"),
    data,
  );
  const expected = {
    bomb: 13,
    enemy: 3,
    player_idle: 4,
    player_down: 4,
    player_up: 4,
    player_left: 4,
    player_right: 4,
    coin: 6,
    breakable: 3,
    wall: 1,
    floor: 1,
    corner: 1,
  };
  for (const [name, count] of Object.entries(expected)) {
    const png = fs.readFileSync(
      path.join(__dirname, "../web/art", name + ".png"),
    );
    assert.equal(png.readUInt32BE(16), count * 16);
    assert.equal(png.readUInt32BE(20), 16);
    assert.equal(
      data.window.assets[name],
      "data:image/png;base64," + png.toString("base64"),
    );
  }
});
test("bottom wall and bottom-left corner rotate around the perimeter", () => {
  const s = setup();
  for (const [cols, rows] of [[15, 15], [9, 7]]) {
    const r = cols - 1, b = rows - 1;
    const cases = [
      [0, b, "corner", 0], [0, 0, "corner", 1],
      [r, 0, "corner", 2], [r, b, "corner", 3],
      [2, b, "wall", 0], [0, 2, "wall", 1],
      [2, 0, "wall", 2], [r, 2, "wall", 3],
      [2, 2, "wall", 0],
    ];
    for (const [x, y, key, turns] of cases) {
      const pose = s.wallPose(x, y, cols, rows);
      assert.equal(pose.key, key);
      assert.equal(pose.turns, turns);
    }
  }
});
