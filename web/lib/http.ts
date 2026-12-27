import { NextRequest, NextResponse } from "next/server";
import { callRpc, grpcStatusToHttp } from "./grpc";
import { logger } from "./logger";

export function jsonError(err: unknown) {
  const e = err as { code?: number; details?: string; message?: string };
  const status = grpcStatusToHttp(e.code);
  return NextResponse.json(
    { error: e.details || e.message || "request failed" },
    { status }
  );
}

export function bearer(req: NextRequest): string | null {
  return req.headers.get("authorization");
}

export async function rpcJson<T>(
  service: "auth" | "bike" | "maint",
  method: string,
  request: unknown,
  authHeader?: string | null
) {
  const started = Date.now();
  logger.debug({ rpc_service: service, method }, "bff rpc started");
  try {
    const data = await callRpc<T>(service, method, request, authHeader);
    logger.info(
      {
        rpc_service: service,
        method,
        duration_ms: Date.now() - started,
      },
      "bff rpc completed"
    );
    return NextResponse.json(data);
  } catch (err) {
    const e = err as { code?: number; details?: string; message?: string };
    const status = grpcStatusToHttp(e.code);
    const attrs = {
      rpc_service: service,
      method,
      grpc_code: e.code,
      http_status: status,
      duration_ms: Date.now() - started,
      error: e.details || e.message || "request failed",
    };
    if (status >= 500) {
      logger.error(attrs, "bff rpc failed");
    } else {
      logger.info(attrs, "bff rpc rejected");
    }
    return jsonError(err);
  }
}
