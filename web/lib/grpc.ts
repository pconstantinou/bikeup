import path from "path";
import * as grpc from "@grpc/grpc-js";
import * as protoLoader from "@grpc/proto-loader";

const PROTO_DIR = process.env.PROTO_DIR || path.join(process.cwd(), "..", "proto");

type Unary = (
  req: unknown,
  meta: grpc.Metadata,
  cb: (err: grpc.ServiceError | null, res: unknown) => void
) => void;

let cached: {
  auth: Record<string, Unary>;
  bike: Record<string, Unary>;
  maint: Record<string, Unary>;
} | null = null;

function load() {
  if (cached) return cached;
  const def = protoLoader.loadSync(
    [
      "bikeup/v1/common.proto",
      "bikeup/v1/auth.proto",
      "bikeup/v1/bike.proto",
      "bikeup/v1/maintenance.proto",
    ],
    {
      includeDirs: [PROTO_DIR],
      keepCase: true,
      longs: String,
      enums: String,
      defaults: true,
      oneofs: true,
    }
  );
  const proto = grpc.loadPackageDefinition(def) as any;
  const addr = process.env.GRPC_ADDR || "127.0.0.1:9090";
  const creds = grpc.credentials.createInsecure();
  cached = {
    auth: new proto.bikeup.v1.AuthService(addr, creds),
    bike: new proto.bikeup.v1.BikeService(addr, creds),
    maint: new proto.bikeup.v1.MaintenanceService(addr, creds),
  };
  return cached;
}

function metadataFrom(authHeader?: string | null) {
  const md = new grpc.Metadata();
  if (authHeader) md.set("authorization", authHeader);
  return md;
}

export function callRpc<T>(
  service: "auth" | "bike" | "maint",
  method: string,
  request: unknown,
  authHeader?: string | null
): Promise<T> {
  const clients = load();
  const client = clients[service];
  const fn = client[method];
  if (!fn) {
    return Promise.reject(new Error(`unknown method ${method}`));
  }
  return new Promise((resolve, reject) => {
    fn.call(client, request, metadataFrom(authHeader), (err, res) => {
      if (err) reject(err);
      else resolve(res as T);
    });
  });
}

export function grpcStatusToHttp(code?: number): number {
  switch (code) {
    case grpc.status.INVALID_ARGUMENT:
      return 400;
    case grpc.status.UNAUTHENTICATED:
      return 401;
    case grpc.status.NOT_FOUND:
      return 404;
    case grpc.status.ALREADY_EXISTS:
      return 409;
    default:
      return 500;
  }
}
