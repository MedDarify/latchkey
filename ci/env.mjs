// Makes .env from .env.example, with a secret of its own for every "change-me". An existing .env stays as it is.
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { randomBytes } from "node:crypto";

const at = (name) => new URL(`../${name}`, import.meta.url);
const example = readFileSync(at(".env.example"), "utf8");
if (existsSync(at(".env"))) {
	const now = readFileSync(at(".env"), "utf8");
	const known = new Set(now.split("\n").map((l) => l.split("=")[0]));
	const more = example.split("\n").filter((l) => /^[A-Z_]+=/.test(l) && !known.has(l.split("=")[0]));
	if (more.length) writeFileSync(at(".env"), `${now.trimEnd()}\n${more.join("\n").replaceAll("change-me", () => randomBytes(18).toString("hex"))}\n`);
	console.log(more.length ? `Added ${more.length} new settings to .env` : ".env is ready");
} else {
	writeFileSync(at(".env"), example.replaceAll("=change-me", () => `=${randomBytes(18).toString("hex")}`), { mode: 0o600 });
	console.log("Wrote .env");
}
