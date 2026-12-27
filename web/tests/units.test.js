import test from "node:test";
import assert from "node:assert/strict";

const KM_PER_MILE = 1.609344;

function roundTenth(value) {
  return Math.round(value * 10) / 10;
}

function milesToDisplay(miles, unit) {
  return unit === "km" ? miles * KM_PER_MILE : miles;
}

function displayToMiles(display, unit, originalMiles) {
  if (unit === "mi") return display;
  if (originalMiles !== undefined && originalMiles !== null && !Number.isNaN(originalMiles)) {
    if (roundTenth(display) === roundTenth(milesToDisplay(originalMiles, "km"))) {
      return originalMiles;
    }
  }
  return display / KM_PER_MILE;
}

test("one mile converts to 1.609344 kilometers", () => {
  assert.equal(milesToDisplay(1, "km"), 1.609344);
  assert.equal(milesToDisplay(1, "mi"), 1);
});

test("unchanged kilometer display keeps the stored miles", () => {
  const miles = 8718.3;
  const shown = roundTenth(milesToDisplay(miles, "km"));
  assert.equal(displayToMiles(shown, "km", miles), miles);
});

test("edited kilometer input converts back to miles", () => {
  assert.equal(roundTenth(displayToMiles(100, "km")), 62.1);
});
