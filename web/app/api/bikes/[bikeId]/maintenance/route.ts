import { NextRequest } from "next/server";
import { bearer, rpcJson } from "@/lib/http";

export async function GET(
  req: NextRequest,
  { params }: { params: Promise<{ bikeId: string }> }
) {
  const { bikeId } = await params;
  return rpcJson("bike", "ListMaintenanceHistory", { bike_id: bikeId }, bearer(req));
}

export async function POST(
  req: NextRequest,
  { params }: { params: Promise<{ bikeId: string }> }
) {
  const { bikeId } = await params;
  const body = await req.json();
  const payload: Record<string, unknown> = {
    bike_id: bikeId,
    miles: Number(body.miles),
    component_id: body.component_id || body.componentId,
  };
  if (body.performed_at || body.performedAt) {
    payload.performed_at = body.performed_at || body.performedAt;
  }
  return rpcJson("bike", "PerformMaintenance", payload, bearer(req));
}
