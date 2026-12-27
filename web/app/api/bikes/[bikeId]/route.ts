import { NextRequest } from "next/server";
import { bearer, rpcJson } from "@/lib/http";

export async function PATCH(
  req: NextRequest,
  { params }: { params: Promise<{ bikeId: string }> }
) {
  const { bikeId } = await params;
  const body = await req.json();
  return rpcJson(
    "bike",
    "UpdateBike",
    { bike_id: bikeId, name: body.name, brand: body.brand },
    bearer(req)
  );
}
