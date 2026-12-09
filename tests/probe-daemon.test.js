const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const crypto = require("node:crypto");
const { spawnSync } = require("node:child_process");
const Daemon = require("./load.js")("state/Daemon.js");

const ASSET = "whisker-daemon-linux-amd64";
// A fake Daemon that prints the right version and leaves a mark when it runs.
const BODY = '#!/bin/sh\ntouch "$(dirname "$0")/ran"\necho 1.2.3\n';
const sha = (text) => crypto.createHash("sha256").update(text).digest("hex");

// Seam: scripts/probe-daemon.sh in a temp plugin tree, as Service.qml runs it, then the startup decision.
function probe({ binary = BODY, sums = `${sha(BODY)}  ${ASSET}\n`, env = {} } = {}) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "whisker-probe-"));
  fs.mkdirSync(path.join(dir, "scripts"));
  fs.mkdirSync(path.join(dir, "bin"));
  for (const script of ["probe-daemon.sh", "daemon-sum.sh"])
    fs.copyFileSync(path.join(__dirname, "..", "scripts", script), path.join(dir, "scripts", script));
  if (sums !== null) fs.writeFileSync(path.join(dir, "SHA256SUMS"), sums);
  if (binary !== null) fs.writeFileSync(path.join(dir, "bin", "whisker-daemon"), binary, { mode: 0o755 });
  const { WHISKER_DEV_DAEMON, ...base } = process.env;
  const out = spawnSync("sh", [path.join(dir, "scripts", "probe-daemon.sh")], { env: { ...base, ...env } }).stdout.toString();
  return { action: Daemon.versionStep("1.2.3", out, false).action, ran: fs.existsSync(path.join(dir, "bin", "ran")) };
}

test("the release binary runs and starts", () => {
  assert.deepEqual(probe(), { action: "start", ran: true });
});

test("a binary with the right version but another hash never runs and is downloaded", () => {
  assert.deepEqual(probe({ binary: BODY + "# changed\n" }), { action: "download", ran: false });
});

test("a missing binary is downloaded", () => {
  assert.deepEqual(probe({ binary: null }), { action: "download", ran: false });
});

test("a missing SHA256SUMS never runs the binary", () => {
  assert.deepEqual(probe({ sums: null }), { action: "download", ran: false });
});

test("WHISKER_DEV_DAEMON=1 runs a local build", () => {
  assert.deepEqual(probe({ binary: BODY + "# dev\n", env: { WHISKER_DEV_DAEMON: "1" } }), { action: "start", ran: true });
});
