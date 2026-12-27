import { NextRequest } from "next/server";
import { bearer, rpcJson } from "@/lib/http";

export async function GET(req: NextRequest) {
  return rpcJson("bike", "ListBikes", {}, bearer(req));
}

export async function POST(req: NextRequest) {
  const body = await req.json();
  return rpcJson(
    "bike",
    "CreateBike",
    {
      name: body.name,
      brand: body.brand,
      current_miles: Number(body.current_miles ?? body.currentMiles ?? 0),
    },
    bearer(req)
  );
}
