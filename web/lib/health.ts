import path from "path";
import * as grpc from "@grpc/grpc-js";
import * as protoLoader from "@grpc/proto-loader";

const PROTO_DIR = process.env.PROTO_DIR || path.join(process.cwd(), "..", "proto");

type HealthClient = {
  Check: (
    req: { service: string },
    metadata: grpc.Metadata,
    options: grpc.CallOptions,
    cb: (err: grpc.ServiceError | null, res: { status?: string | number }) => void
  ) => void;
};

let client: HealthClient | null = null;

function healthClient(): HealthClient {
  if (client) return client;
  const def = protoLoader.loadSync("grpc/health/v1/health.proto", {
    includeDirs: [PROTO_DIR],
    keepCase: true,
    longs: String,
    enums: String,
    defaults: true,
    oneofs: true,
  });
  const proto = grpc.loadPackageDefinition(def) as any;
  const addr = process.env.GRPC_ADDR || "127.0.0.1:9090";
  const created = new proto.grpc.health.v1.Health(addr, grpc.credentials.createInsecure()) as HealthClient;
  client = created;
  return created;
}

export function checkApiHealth(timeoutMs = 2000): Promise<void> {
  const health = healthClient();
  return new Promise((resolve, reject) => {
    health.Check(
      { service: "" },
      new grpc.Metadata(),
      { deadline: new Date(Date.now() + timeoutMs) },
      (err, res) => {
        if (err) {
          reject(err);
          return;
        }
        if (res?.status !== "SERVING" && res?.status !== 1) {
          reject(new Error(`api health status ${res?.status ?? "unknown"}`));
          return;
        }
        resolve();
      }
    );
  });
}
