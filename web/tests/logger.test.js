import test from "node:test";
import assert from "node:assert/strict";

const allowed = new Set(["debug", "info", "error"]);

function resolveLevel(raw) {
  const requested = (raw || "info").toLowerCase();
  return allowed.has(requested) ? requested : "info";
}

test("logger accepts debug, info, and error", () => {
  assert.equal(resolveLevel("debug"), "debug");
  assert.equal(resolveLevel("INFO"), "info");
  assert.equal(resolveLevel("error"), "error");
  assert.equal(resolveLevel(""), "info");
  assert.equal(resolveLevel("trace"), "info");
});
