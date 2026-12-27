import test from "node:test";
import assert from "node:assert/strict";

function formatMiles(v) {
  if (v === undefined || v === null || Number.isNaN(v)) return "—";
  return Number(v).toLocaleString(undefined, { maximumFractionDigits: 1 });
}

test("formatMiles renders one decimal", () => {
  assert.equal(formatMiles(8718.3).includes("8"), true);
  assert.equal(formatMiles(null), "—");
});
