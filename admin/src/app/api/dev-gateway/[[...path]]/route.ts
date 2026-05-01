import { NextRequest, NextResponse } from "next/server";

function gatewayBase(): string {
  const raw =
    process.env.API_GATEWAY_URL?.trim() ||
    process.env.NEXT_PUBLIC_API_BASE_URL?.trim() ||
    "http://localhost:8080";
  return raw.replace(/\/+$/, "");
}

function truncateUtf8(buf: ArrayBuffer, maxBytes: number): string {
  if (!buf.byteLength) return "(empty)";
  const slice = buf.byteLength > maxBytes ? buf.slice(0, maxBytes) : buf;
  const text = new TextDecoder("utf-8", { fatal: false }).decode(slice);
  return buf.byteLength > maxBytes ? `${text}…` : text;
}

async function proxy(req: NextRequest, segments: string[]) {
  if (process.env.NODE_ENV !== "development") {
    return NextResponse.json({ error: "not available" }, { status: 404 });
  }

  const targetPath = `/${segments.join("/")}`;
  const upstreamURL = `${gatewayBase()}${targetPath}${req.nextUrl.search}`;

  const headers = new Headers();
  const auth = req.headers.get("authorization");
  if (auth) headers.set("Authorization", auth);
  const actAs = req.headers.get("x-act-as-user");
  if (actAs) headers.set("X-Act-As-User", actAs);
  const apiKey = req.headers.get("x-api-key");
  if (apiKey) headers.set("X-API-Key", apiKey);
  const ct = req.headers.get("content-type");
  if (ct) headers.set("Content-Type", ct);

  const body =
    req.method === "GET" || req.method === "HEAD"
      ? undefined
      : await req.arrayBuffer();

  let reqSnippet = "";
  if (body && body.byteLength > 0 && ct?.includes("application/json")) {
    reqSnippet = truncateUtf8(body, 1500);
  }

  const started = Date.now();
  let upstream: Response;
  try {
    upstream = await fetch(upstreamURL, {
      method: req.method,
      headers,
      body: body && body.byteLength > 0 ? body : undefined,
    });
  } catch (e) {
    const ms = Date.now() - started;
    console.error(
      `[dev-gateway] ${req.method} ${targetPath}${req.nextUrl.search} FETCH FAILED (${ms}ms)`,
      e
    );
    return NextResponse.json(
      { error: "upstream_unreachable", detail: String(e) },
      { status: 502 }
    );
  }

  const ms = Date.now() - started;
  const respBuf = await upstream.arrayBuffer();
  const respCt = upstream.headers.get("content-type");

  console.log(
    `[dev-gateway] ${req.method} ${targetPath}${req.nextUrl.search} -> ${upstream.status} (${ms}ms)`
  );
  if (reqSnippet) {
    console.log(`[dev-gateway] request body: ${reqSnippet}`);
  }
  if (respCt?.includes("application/json")) {
    console.log(`[dev-gateway] response body: ${truncateUtf8(respBuf, 2000)}`);
  } else if (respBuf.byteLength > 0) {
    console.log(
      `[dev-gateway] response: ${respCt ?? "no content-type"} (${respBuf.byteLength} bytes)`
    );
  }

  const out = new NextResponse(respBuf, { status: upstream.status });
  if (respCt) out.headers.set("Content-Type", respCt);
  const retryAfter = upstream.headers.get("retry-after");
  if (retryAfter) out.headers.set("Retry-After", retryAfter);
  return out;
}

export async function GET(
  req: NextRequest,
  ctx: { params: Promise<{ path?: string[] }> }
) {
  const { path = [] } = await ctx.params;
  return proxy(req, path);
}

export async function POST(
  req: NextRequest,
  ctx: { params: Promise<{ path?: string[] }> }
) {
  const { path = [] } = await ctx.params;
  return proxy(req, path);
}

export async function PUT(
  req: NextRequest,
  ctx: { params: Promise<{ path?: string[] }> }
) {
  const { path = [] } = await ctx.params;
  return proxy(req, path);
}

export async function PATCH(
  req: NextRequest,
  ctx: { params: Promise<{ path?: string[] }> }
) {
  const { path = [] } = await ctx.params;
  return proxy(req, path);
}

export async function DELETE(
  req: NextRequest,
  ctx: { params: Promise<{ path?: string[] }> }
) {
  const { path = [] } = await ctx.params;
  return proxy(req, path);
}

export async function OPTIONS(
  req: NextRequest,
  ctx: { params: Promise<{ path?: string[] }> }
) {
  const { path = [] } = await ctx.params;
  return proxy(req, path);
}
