import { NextRequest } from "next/server";
import { bearer, rpcJson } from "@/lib/http";

export async function GET(req: NextRequest) {
  return rpcJson("auth", "GetAccount", {}, bearer(req));
}
