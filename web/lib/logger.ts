import pino from "pino";

const allowed = new Set(["debug", "info", "error"]);
const requested = (process.env.LOG_LEVEL || "info").toLowerCase();
const level = allowed.has(requested) ? requested : "info";

export const logger = pino({
  level,
  messageKey: "msg",
  timestamp: pino.stdTimeFunctions.isoTime,
  base: {
    service: process.env.SERVICE_NAME || "bikeup-web",
  },
  formatters: {
    level(label) {
      return { level: label };
    },
  },
  redact: {
    paths: [
      "password",
      "token",
      "id_token",
      "authorization",
      "req.headers.authorization",
      "*.password",
      "*.token",
      "*.id_token",
    ],
    censor: "[redacted]",
  },
});

if (!allowed.has(requested) && process.env.LOG_LEVEL) {
  logger.error({ requested: process.env.LOG_LEVEL }, "LOG_LEVEL must be debug, info, or error");
}
