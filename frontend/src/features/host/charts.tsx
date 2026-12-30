"use client";

import { Bar, BarChart, CartesianGrid, Cell, Line, LineChart, ReferenceLine, XAxis, YAxis } from "recharts";
import { type ChartConfig, ChartContainer, ChartTooltip } from "@/components/ui/chart";
import { long, monthName, monthShort, short } from "@/lib/day";
import { count, mad, plural } from "@/lib/format";
import type { Demand, Month } from "@/lib/types";

const Tip = ({ title, rows }: { title: string; rows: [string, string, string?][] }) => (
  <div className="box min-w-44 rounded-xl p-3 text-sm shadow-lift">
    <p className="font-medium">{title}</p>
    {rows.map(([name, value, color]) => (
      <p key={name} className="mt-1 flex items-center gap-2 text-soft">
        {color && <span className="size-2.5 rounded-[3px]" style={{ background: color }} />}
        <span className="flex-1">{name}</span>
        <span className="figure text-ink">{value}</span>
      </p>
    ))}
  </div>
);

export const Legend = ({ items }: { items: [string, string][] }) => (
  <ul className="flex flex-wrap gap-x-5 gap-y-1 text-sm text-soft">
    {items.map(([name, color]) => (
      <li key={name} className="flex items-center gap-2">
        <span className="size-2.5 rounded-[3px]" style={{ background: color }} aria-hidden /> {name}
      </li>
    ))}
  </ul>
);

/** The same numbers as text, for people who do not see the chart or want to copy them. */
const Table = ({ name, head, rows }: { name: string; head: string[]; rows: string[][] }) => (
  <details className="mt-3 text-sm">
    <summary className="ring-focus w-fit cursor-pointer rounded-sm text-soft hover:text-ink">{name}</summary>
    <div className="mt-2 max-h-64 overflow-auto">
      <table className="figure w-full text-left">
        <thead>
          <tr className="border-b">
            {head.map((h, i) => (
              <th key={h} className={i ? "py-1.5 text-right font-medium" : "py-1.5 font-medium"}>
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r[0]} className="border-b last:border-0">
              {r.map((c, i) => (
                <td key={i} className={i ? "py-1.5 text-right" : "py-1.5"}>
                  {c}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  </details>
);

const axis = { tickLine: false, axisLine: false, tickMargin: 8 } as const;
const money: ChartConfig = { sent: { label: "Sent to you", color: "var(--chart-1)" }, coming: { label: "Coming", color: "var(--chart-3)" } };

export function EarningsChart({ months }: { months: Month[] }) {
  return (
    <div>
      <Legend items={[["Sent to you", "var(--chart-1)"], ["Coming", "var(--chart-3)"]]} />
      <ChartContainer config={money} className="mt-4 aspect-auto h-60 w-full">
        <BarChart data={months} margin={{ left: 0, right: 0 }} barCategoryGap="28%">
          <CartesianGrid vertical={false} stroke="var(--line)" />
          <XAxis dataKey="month" {...axis} tickFormatter={(m: string) => monthShort(`${m.slice(0, 7)}-01`)} />
          <YAxis {...axis} width={48} tickFormatter={(v: number) => (v ? `${count(v / 100_000)}k` : "0")} />
          <ChartTooltip cursor={{ fill: "var(--panel)" }} content={({ active, payload }) => active && payload?.[0] && <Tip title={monthName(`${(payload[0].payload as Month).month.slice(0, 7)}-01`)} rows={[["Sent to you", mad((payload[0].payload as Month).sent), "var(--chart-1)"], ["Coming", mad((payload[0].payload as Month).coming), "var(--chart-3)"]]} />} />
          <Bar dataKey="sent" stackId="a" fill="var(--color-sent)" maxBarSize={34} stroke="var(--sheet)" strokeWidth={1.5} isAnimationActive={false} />
          <Bar dataKey="coming" stackId="a" fill="var(--color-coming)" radius={[4, 4, 0, 0]} maxBarSize={34} stroke="var(--sheet)" strokeWidth={1.5} isAnimationActive={false} />
        </BarChart>
      </ChartContainer>
      <Table name="Show the numbers" head={["Month", "Sent", "Coming"]} rows={months.map((m) => [monthName(`${m.month.slice(0, 7)}-01`), mad(m.sent), mad(m.coming)])} />
    </div>
  );
}

const looks: ChartConfig = { searches: { label: "People who look", color: "var(--chart-1)" } };
const prices: ChartConfig = { price: { label: "Your price", color: "var(--chart-1)" }, others: { label: "Homes like yours", color: "var(--chart-2)" } };

export function DemandCharts({ demand }: { demand: Demand }) {
  const days = demand.days.slice(0, 60);
  return (
    <div className="grid gap-x-12 gap-y-10 lg:grid-cols-2">
      <div>
        <h3 className="text-base">People who look for each night</h3>
        <div className="mt-2">
          <Legend items={[["Free nights", "var(--chart-1)"], ["Booked nights", "var(--chart-3)"]]} />
        </div>
        <ChartContainer config={looks} className="mt-4 aspect-auto h-52 w-full">
          <BarChart data={days} margin={{ left: 0, right: 0 }} barCategoryGap={2}>
            <CartesianGrid vertical={false} stroke="var(--line)" />
            <XAxis dataKey="day" {...axis} minTickGap={40} tickFormatter={short} />
            <YAxis {...axis} width={38} allowDecimals={false} />
            <ReferenceLine y={demand.usual} stroke="var(--ink)" strokeDasharray="4 4" strokeOpacity={0.5} label={{ value: "Usual", position: "insideTopRight", fill: "var(--soft)", fontSize: 12 }} />
            <ChartTooltip cursor={{ fill: "var(--panel)" }} content={({ active, payload }) => { const d = payload?.[0]?.payload as Demand["days"][number] | undefined; return active && d && <Tip title={long(d.day)} rows={[[plural(d.searches, "person looks", "people look"), d.booked ? "Booked" : "Free"], ["Your price", mad(d.price)]]} />; }} />
            <Bar dataKey="searches" radius={[2, 2, 0, 0]} isAnimationActive={false}>
              {days.map((d) => (
                <Cell key={d.day} fill={d.booked ? "var(--chart-3)" : "var(--chart-1)"} />
              ))}
            </Bar>
          </BarChart>
        </ChartContainer>
      </div>
      <div>
        <h3 className="text-base">Your price and homes like yours</h3>
        <div className="mt-2">
          <Legend items={[["Your price", "var(--chart-1)"], ["Homes like yours", "var(--chart-2)"]]} />
        </div>
        <ChartContainer config={prices} className="mt-4 aspect-auto h-52 w-full">
          <LineChart data={days} margin={{ left: 0, right: 4 }}>
            <CartesianGrid vertical={false} stroke="var(--line)" />
            <XAxis dataKey="day" {...axis} minTickGap={40} tickFormatter={short} />
            <YAxis {...axis} width={48} domain={[(low: number) => Math.floor((low * 0.75) / 20_000) * 20_000, (high: number) => Math.ceil((high * 1.1) / 20_000) * 20_000]} tickFormatter={(v: number) => count(v / 100)} />
            <ChartTooltip cursor={{ stroke: "var(--ink)", strokeOpacity: 0.3 }} content={({ active, payload }) => { const d = payload?.[0]?.payload as Demand["days"][number] | undefined; return active && d && <Tip title={long(d.day)} rows={[["Your price", mad(d.price), "var(--chart-1)"], ["Homes like yours", d.others ? mad(d.others) : "None", "var(--chart-2)"]]} />; }} />
            <Line type="stepAfter" dataKey="others" stroke="var(--color-others)" strokeWidth={2} dot={false} isAnimationActive={false} />
            <Line type="stepAfter" dataKey="price" stroke="var(--color-price)" strokeWidth={2} dot={false} isAnimationActive={false} />
          </LineChart>
        </ChartContainer>
      </div>
      <div className="lg:col-span-2">
        <Table name="Show the numbers of both charts" head={["Night", "People who look", "Your price", "Homes like yours", ""]} rows={days.map((d) => [long(d.day), String(d.searches), mad(d.price), d.others ? mad(d.others) : "", d.booked ? "Booked" : ""])} />
      </div>
    </div>
  );
}
