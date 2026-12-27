"use client";

import { createContext, useContext, useEffect, useMemo, useState } from "react";
import {
  DistanceUnit,
  displayToMiles,
  formatDistanceNumber,
  milesToDisplay,
  readStoredUnit,
  roundTenth,
  storeUnit,
  unitName,
  unitSuffix,
} from "@/lib/units";

type UnitsContextValue = {
  unit: DistanceUnit;
  setUnit: (unit: DistanceUnit) => void;
  suffix: string;
  name: string;
  formatDistance: (miles?: number | null) => string;
  formatNumber: (miles?: number | null) => string;
  fromMiles: (miles: number) => number;
  toMiles: (display: number, originalMiles?: number | null) => number;
};

const UnitsContext = createContext<UnitsContextValue | null>(null);

export function UnitsProvider({ children }: { children: React.ReactNode }) {
  const [unit, setUnitState] = useState<DistanceUnit>("mi");

  useEffect(() => {
    setUnitState(readStoredUnit());
  }, []);

  const value = useMemo<UnitsContextValue>(() => {
    function setUnit(next: DistanceUnit) {
      storeUnit(next);
      setUnitState(next);
    }
    return {
      unit,
      setUnit,
      suffix: unitSuffix(unit),
      name: unitName(unit),
      formatDistance: (miles) => {
        const formatted = formatDistanceNumber(miles, unit);
        return formatted === "—" ? formatted : `${formatted} ${unitSuffix(unit)}`;
      },
      formatNumber: (miles) => formatDistanceNumber(miles, unit),
      fromMiles: (miles) => roundTenth(milesToDisplay(miles, unit)),
      toMiles: (display, originalMiles) => displayToMiles(display, unit, originalMiles),
    };
  }, [unit]);

  return <UnitsContext.Provider value={value}>{children}</UnitsContext.Provider>;
}

export function useUnits() {
  const value = useContext(UnitsContext);
  if (!value) {
    throw new Error("useUnits must be used within UnitsProvider");
  }
  return value;
}
