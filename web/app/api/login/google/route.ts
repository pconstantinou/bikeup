import { NextRequest } from "next/server";
import { rpcJson } from "@/lib/http";

export async function POST(req: NextRequest) {
  const body = await req.json();
  return rpcJson("auth", "LoginWithGoogle", {
    id_token: body.idToken || body.id_token,
  });
}
