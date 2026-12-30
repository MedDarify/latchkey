import { connection } from "next/server";

/** The version of the web app that is answering. After a deploy the smoke test waits until all copies say the new one. */
export async function GET() {
  await connection();
  return Response.json({ version: process.env.VERSION ?? "latest" }, { headers: { "cache-control": "no-store" } });
}
