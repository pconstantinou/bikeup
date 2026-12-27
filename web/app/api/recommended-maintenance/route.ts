import { NextRequest } from "next/server";
import { bearer, rpcJson } from "@/lib/http";

export async function GET(req: NextRequest) {
  return rpcJson("maint", "ListRecommendedMaintenance", {}, bearer(req));
}

export async function PUT(req: NextRequest) {
  const body = await req.json();
  return rpcJson(
    "maint",
    "RecommendedMaintenance",
    {
      component: body.component,
      miles_frequency: Number(body.miles_frequency ?? body.milesFrequency),
    },
    bearer(req)
  );
}
