// Uses Latchkey as people do, through the web app: SITE=http://localhost:3900 node ci/smoke.mjs
// It needs SAMPLE_PASSWORD. EXPECT is the version that must answer; without it any version is fine.
const site = process.env.SITE ?? "http://localhost:3900";
const { SAMPLE_PASSWORD = "latchkey-demo", EXPECT } = process.env;
const must = (ok, what) => {
	if (!ok) throw new Error(`Failed: ${what}`);
	console.log(`ok  ${what}`);
};
/** Asks again until there is something. Between two services lies Kafka, so an answer needs a moment. */
const until = async (look, what, seconds = 30) => {
	for (const end = Date.now() + seconds * 1000; Date.now() < end; await new Promise((r) => setTimeout(r, 250))) {
		const found = await look().catch(() => null);
		if (found) return found;
	}
	throw new Error(`Failed: ${what}`);
};
const call = async (method, path, body, cookie) => {
	const r = await fetch(`${site}/api${path}`, { method, headers: { origin: site, ...(body && { "content-type": "application/json" }), ...(cookie && { cookie }) }, body: body && JSON.stringify(body) });
	return { status: r.status, body: await r.json().catch(() => null), cookie: r.headers.getSetCookie()[0]?.split(";")[0] };
};

// During a deploy old and new copies answer side by side. So after the first new answer, twenty more connections must all say the same.
const ask = async (path) => (await fetch(site + path, { headers: { connection: "close" } })).json();
const now = async () => {
	const [web, api] = await Promise.all([ask("/version"), ask("/api/health")]);
	return api.services.every((s) => s.up) && (!EXPECT || (web.version === EXPECT && api.version === EXPECT)) && api;
};
const health = await until(async () => (await now()) && (await Promise.all(Array.from({ length: EXPECT ? 20 : 1 }, now))).reduce((a, b) => a && b),
	`all services answer${EXPECT ? ` with version ${EXPECT}` : ""}`, Number(process.env.WAIT ?? 60));
must(true, `version ${health.version}: ${health.services.map((s) => s.name).join(", ")} are well`);

const pages = ["/", "/search?place=Fes", "/stays/hom_green_door", "/login", "/trips", "/lists", "/messages", "/host", "/invites/springwithadamandsara"];
const closed = (await Promise.all(pages.map(async (p) => [p, (await fetch(site + p)).status]))).filter(([, s]) => s !== 200);
must(!closed.length, `${pages.length} pages open ${closed.map((c) => c.join(" ")).join(", ")}`);
const read = async (p) => (await fetch(site + p)).text();
const towns = (await call("GET", "/towns")).body;
const [first, stay] = await Promise.all([read("/"), read("/stays/hom_green_door")]);
must(towns.length === 9 && towns.every((t) => first.includes(t.local)), "the first page comes with the doors of all nine towns");
must(/<title>Riad with the green door/.test(stay), "the page of a home comes with its name");
must((await fetch(`${site}/no-such-page`)).status === 404, "a wrong address says so");
must((await call("GET", "/trips")).status === 401, "nobody sees trips without a sign-in");
must((await call("GET", "/homes")).body.count >= 26, "the homes are there");
must((await call("GET", `/wish?text=${encodeURIComponent("a quiet riad in Fes for four")}`)).body.place === "Fes", "a sentence becomes filters");

const signIn = async (name) => {
	const r = await call("POST", "/session", { email: `${name}@latchkey.test`, password: SAMPLE_PASSWORD });
	must(r.status === 200 && r.cookie, `${name} signs in`);
	return r.cookie;
};
const adam = await signIn("adam");
const get = async (path) => (await call("GET", path, null, adam)).body;

// Three free nights, as far away as possible, so nobody is in the way.
const home = "hom_white_fountain";
const { days } = await get(`/homes/${home}/calendar`);
const at = days.findLastIndex((d, i) => i > 30 && days.slice(i, i + 3).length === 3 && days.slice(i, i + 3).every((n) => n.free));
const book = { homeId: home, from: days[at].day, to: days[at + 3]?.day ?? new Date(Date.parse(days[at + 2].day) + 864e5).toISOString().slice(0, 10), guests: 3, friends: ["Nora"], note: "" };
const trip = await call("POST", "/trips", book, adam);
must(trip.body?.state === "HELD", `the home is held for two people (${trip.status} ${trip.body?.message ?? ""})`);
must((await call("POST", "/trips", book, adam)).status === 409, "the same nights cannot be sold twice");

const { shares } = await until(async () => {
	const b = await get(`/bills/${trip.body.id}`);
	return b.shares?.length === 2 && b;
}, "the bill has two parts");
const card = { month: 12, year: new Date().getFullYear() + 2, code: "123" };
must((await call("POST", `/pay/${shares[0].token}`, { ...card, number: "4000000000000002" })).status === 400, "a refused card pays nothing");
for (const s of shares) must((await call("POST", `/pay/${s.token}`, { ...card, number: "4242424242424242" })).status === 200, `${s.name} pays a part`);
const state = (s) => async () => (await get(`/trips/${trip.body.id}`)).state === s;
await until(state("CONFIRMED"), "the trip is booked when both have paid");
must(true, "the trip is booked when both have paid");

// Leaves the calendar as it was.
await call("POST", `/trips/${trip.body.id}/cancel`, { why: "Only a test" }, adam);
await until(async () => (await get(`/bills/${trip.body.id}`)).back > 0, "the money goes back");
must(true, "the trip is cancelled and the money goes back");
console.log("All good.");
