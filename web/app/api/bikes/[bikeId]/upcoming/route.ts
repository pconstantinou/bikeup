import { NextRequest } from "next/server";
import { bearer, rpcJson } from "@/lib/http";

export async function GET(
  req: NextRequest,
  { params }: { params: Promise<{ bikeId: string }> }
) {
  const { bikeId } = await params;
  return rpcJson(
    "bike",
    "ListUpcomingMaintenanceForBike",
    { bike_id: bikeId },
    bearer(req)
  );
}
