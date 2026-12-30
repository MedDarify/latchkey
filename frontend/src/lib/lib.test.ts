import { describe, expect, it } from "vitest";
import { add, month, nights, span, today, weeks } from "@/lib/day";
import { fromWish, on, read, stay, write } from "@/lib/filter";
import { exact, left, mad, plural } from "@/lib/format";
import { picker } from "@/lib/pick";

describe("days", () => {
  it("counts over the end of a month, a leap day and a clock change", () => {
    expect(add("2027-12-31", 1)).toBe("2028-01-01");
    expect(add("2028-02-28", 1)).toBe("2028-02-29");
    expect(nights("2027-03-27", "2027-03-30")).toBe(3);
  });
  it("uses the day in Morocco, not in the country of the reader", () => {
    expect(today(new Date("2027-06-30T23:30:00Z"))).toBe("2027-06-30");
    expect(today(new Date("2027-07-01T00:30:00+01:00"))).toBe("2027-06-30");
  });
  it("starts a month on the right weekday", () => {
    const feb = weeks("2027-02-01"); // a Monday, and 28 days
    expect(feb[0]).toBe("2027-02-01");
    expect(feb).toHaveLength(28);
    expect(weeks("2027-05-01").slice(0, 6)).toEqual([null, null, null, null, null, "2027-05-01"]);
    expect(month("2027-01-31", -1)).toBe("2026-12-01");
  });
  it("says a stay in a short way", () => {
    expect(span("2027-03-14", "2027-03-17")).toBe("14 to 17 Mar");
    expect(span("2027-03-30", "2027-04-02")).toBe("30 Mar to 2 Apr");
  });
});

describe("choosing nights", () => {
  const base = { now: "2027-01-01", last: "2027-12-31", minNights: 2 };
  // One night is free on the 8th, and somebody else has the 14th and the 15th.
  const taken = (d: string) => ["2027-01-07", "2027-01-09", "2027-01-14", "2027-01-15"].includes(d);

  it("does not let you arrive where the stay would be too short", () => {
    const { can } = picker({ ...base, from: "", to: "", taken });
    expect(can("2027-01-08")).toBe(false);
    expect(can("2027-01-10")).toBe(true);
    expect(can("2027-01-13")).toBe(false);
    expect(can("2026-12-31")).toBe(false);
  });
  it("lets you leave on the day when the next guest comes, and not later", () => {
    const { leave, can } = picker({ ...base, from: "2027-01-10", to: "", taken });
    expect(can("2027-01-11")).toBe(false);
    expect(leave("2027-01-12")).toBe(true);
    expect(leave("2027-01-14")).toBe(true);
    expect(leave("2027-01-15")).toBe(false);
  });
  it("starts again when you press a day after the next guest", () => {
    const { leave, can } = picker({ ...base, from: "2027-01-10", to: "", taken });
    expect(leave("2027-01-20")).toBe(false);
    expect(can("2027-01-20")).toBe(true);
  });
});

describe("filters in the address", () => {
  it("come back the same", () => {
    const f = { place: "Fes", from: "2027-03-14", to: "2027-03-17", guests: 4, max: 120000, perks: ["POOL", "KITCHEN"], noise: 28, steps: true };
    expect(read(new URLSearchParams(write(f)))).toEqual(f);
    expect(stay(f)).toBe("?from=2027-03-14&to=2027-03-17&guests=4");
    expect(on(f)).toBe(5);
  });
  it("leave out what is empty or broken", () => {
    expect(write({ place: "", perks: [] })).toBe("");
    expect(read(new URLSearchParams("guests=many&steps=no"))).toEqual({});
  });
  it("can be said in words", () => {
    const f = fromWish({ place: "Fes", kind: "", guests: 4, max: 0, perks: [], quiet: true, wifi: false, steps: false, from: "", to: "", heard: [] } as never);
    expect(write(f)).toBe("?place=Fes&guests=4&noise=28");
  });
});

describe("money and time", () => {
  it("shows whole dirhams, and centimes only in a part of a bill", () => {
    expect(mad(426600)).toBe("4,266 MAD");
    expect(exact(142233)).toBe("1,422.33 MAD");
    expect(exact(142200)).toBe("1,422 MAD");
    expect(plural(1, "night")).toBe("1 night");
    expect(plural(2, "night")).toBe("2 nights");
  });
  it("counts down in seconds only when it is close", () => {
    const now = Date.parse("2027-01-01T00:00:00Z");
    expect(left("2027-01-01T23:10:00Z", now)).toBe("23 h");
    expect(left("2027-01-01T01:42:08Z", now)).toBe("1:42:08");
    expect(left("2026-12-31T00:00:00Z", now)).toBe("0:00");
  });
});
