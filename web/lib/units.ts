export type DistanceUnit = "mi" | "km";

export const DISTANCE_UNIT_KEY = "bikeup.distanceUnit";
export const KM_PER_MILE = 1.609344;

export function isDistanceUnit(value: string | null): value is DistanceUnit {
  return value === "mi" || value === "km";
}

export function roundTenth(value: number) {
  return Math.round(value * 10) / 10;
}

export function milesToDisplay(miles: number, unit: DistanceUnit) {
  return unit === "km" ? miles * KM_PER_MILE : miles;
}

export function displayToMiles(display: number, unit: DistanceUnit, originalMiles?: number | null) {
  if (unit === "mi") return display;
  if (originalMiles !== undefined && originalMiles !== null && !Number.isNaN(originalMiles)) {
    if (roundTenth(display) === roundTenth(milesToDisplay(originalMiles, "km"))) {
      return originalMiles;
    }
  }
  return display / KM_PER_MILE;
}

export function formatDistanceNumber(miles?: number | null, unit: DistanceUnit = "mi") {
  if (miles === undefined || miles === null || Number.isNaN(miles)) return "—";
  return milesToDisplay(miles, unit).toLocaleString(undefined, { maximumFractionDigits: 1 });
}

export function unitSuffix(unit: DistanceUnit) {
  return unit === "km" ? "km" : "mi";
}

export function unitName(unit: DistanceUnit) {
  return unit === "km" ? "kilometers" : "miles";
}

export function readStoredUnit(): DistanceUnit {
  if (typeof window === "undefined") return "mi";
  const stored = window.localStorage.getItem(DISTANCE_UNIT_KEY);
  return isDistanceUnit(stored) ? stored : "mi";
}

export function storeUnit(unit: DistanceUnit) {
  window.localStorage.setItem(DISTANCE_UNIT_KEY, unit);
}
