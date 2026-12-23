import { DurableObject } from "cloudflare:workers";

interface Env {
  BACKEND: DurableObjectNamespace<CABackend>;
  MONGO_URI: string;
  MONGO_DB_NAME: string;
  JWT_SECRET: string;
  CORS_ORIGINS: string;
  FRONTEND_URL: string;
  ADMIN_USERNAMES?: string;
  RECOVERY_SECRET?: string;
  SMTP_HOST?: string;
  SMTP_PORT?: string;
  SMTP_EMAIL?: string;
  SMTP_PASSWORD?: string;
}

export class CABackend extends DurableObject<Env> {
  private starting?: Promise<void>;

  async fetch(request: Request): Promise<Response> {
    this.starting ??= this.ready().finally(() => { this.starting = undefined; });
    await this.starting;
    const url = new URL(request.url);
    url.protocol = "http:";
    url.host = "container";
    const forwarded = new Request(url, request);
    forwarded.headers.delete("host");
    // Forward writes once; readiness retries must never repeat registrations.
    return this.ctx.container!.getTcpPort(6969).fetch(forwarded);
  }

  private async ready(): Promise<void> {
    const container = this.ctx.container!;
    if (!container.running) {
      for (const key of ["MONGO_URI", "JWT_SECRET", "CORS_ORIGINS", "FRONTEND_URL"] as const) {
        if (!this.env[key]?.trim()) throw new Error(`Missing configuration: ${key}`);
      }
      container.start({
        image: container.images.base,
        instance: "basic",
        enableInternet: true,
        env: {
          PORT: "6969",
          MONGO_URI: this.env.MONGO_URI,
          MONGO_DB_NAME: this.env.MONGO_DB_NAME || "ca_portal",
          JWT_SECRET: this.env.JWT_SECRET,
          CORS_ORIGINS: this.env.CORS_ORIGINS,
          FRONTEND_URL: this.env.FRONTEND_URL,
          ADMIN_USERNAMES: this.env.ADMIN_USERNAMES || "",
          RECOVERY_SECRET: this.env.RECOVERY_SECRET || "",
          SMTP_HOST: this.env.SMTP_HOST || "",
          SMTP_PORT: this.env.SMTP_PORT || "587",
          SMTP_EMAIL: this.env.SMTP_EMAIL || "",
          SMTP_PASSWORD: this.env.SMTP_PASSWORD || "",
        },
      });
    }
    await container.setInactivityTimeout(5 * 60 * 1000);
    const deadline = Date.now() + 30_000;
    while (Date.now() < deadline) {
      try {
        const response = await container.getTcpPort(6969).fetch("http://container/health", {
          signal: AbortSignal.timeout(2000),
        });
        await response.body?.cancel();
        if (response.ok) return;
      } catch {
        // Retry only the readiness request while Go connects to MongoDB.
      }
      await scheduler.wait(250);
    }
    throw new Error("Backend did not become ready; check container logs and database access");
  }
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    try {
      return await env.BACKEND.getByName("ca-api").fetch(request);
    } catch {
      // Return a readable error to approved browser origins even on a cold-start failure.
      const headers = new Headers({ "Content-Type": "application/json", "Vary": "Origin" });
      const origin = request.headers.get("Origin");
      if (origin && (env.CORS_ORIGINS || "").split(",").map(value => value.trim()).includes(origin)) {
        headers.set("Access-Control-Allow-Origin", origin);
      }
      return new Response(JSON.stringify({ message: "Service temporarily unavailable. Please try again shortly." }), {
        status: 503, headers,
      });
    }
  },
} satisfies ExportedHandler<Env>;
