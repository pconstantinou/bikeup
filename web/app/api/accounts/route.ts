import { NextRequest } from "next/server";
import { rpcJson } from "@/lib/http";

export async function POST(req: NextRequest) {
  const body = await req.json();
  return rpcJson("auth", "CreateAccount", {
    email: body.email,
    password: body.password,
  });
}
