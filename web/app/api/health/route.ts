import { NextResponse } from "next/server";
import { checkApiHealth } from "@/lib/health";
import { logger } from "@/lib/logger";

export async function GET() {
  try {
    await checkApiHealth();
    logger.debug("health check passed");
    return NextResponse.json({ ok: true });
  } catch (err) {
    const message = err instanceof Error ? err.message : "api unavailable";
    logger.error({ error: message }, "health check failed");
    return NextResponse.json({ ok: false }, { status: 503 });
  }
}
