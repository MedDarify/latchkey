"use client";

import type * as maplibre from "maplibre-gl";
import { useTheme } from "next-themes";
import { useEffect, useEffectEvent, useRef, useState } from "react";
import { cn } from "cn";
import { useReady } from "@/lib/hooks";

export type Pin = { id: string; lat: number; lng: number; text: string; name: string };
export type Bounds = { north: number; south: number; east: number; west: number };

const TILES = "https://tiles.openfreemap.org/styles";
const looks = {
  light: { style: "positron", paper: "#f4f7f5", water: "#cfe4e6", green: "#e0ece2", town: "#e9eeeb", street: "#ffffff", label: "#566b63", halo: "#f4f7f5" },
  dark: { style: "dark", paper: "#10241d", water: "#081612", green: "#143027", town: "#152c24", street: "#234539", label: "#9db8ad", halo: "#0a1c16" },
};
const MOROCCO: maplibre.LngLatBoundsLike = [[-10.4, 29.9], [-3, 35.9]];

/** The base map in our colours. Without a network it is plain paper with the pins on it. */
async function base(dark: boolean): Promise<maplibre.StyleSpecification> {
  const l = looks[dark ? "dark" : "light"];
  const plain: maplibre.StyleSpecification = { version: 8, sources: {}, layers: [{ id: "background", type: "background", paint: { "background-color": l.paper } }] };
  try {
    const r = await fetch(`${TILES}/${l.style}`, { signal: AbortSignal.timeout(6000) });
    if (!r.ok) return plain;
    const style = (await r.json()) as maplibre.StyleSpecification;
    style.layers = style.layers.filter((x) => !/shield|boundary_3|boundary_state|oneway/.test(x.id));
    for (const x of style.layers) {
      if (x.type === "background") x.paint = { "background-color": l.paper };
      else if (x.type === "fill") x.paint = { ...x.paint, "fill-color": x.id.startsWith("water") ? l.water : /wood|park/.test(x.id) ? l.green : /residential|building/.test(x.id) ? l.town : l.paper };
      else if (x.type === "line" && /highway|road/.test(x.id)) x.paint = { ...x.paint, "line-color": l.street };
      else if (x.type === "symbol") x.paint = { ...x.paint, "text-color": l.label, "text-halo-color": l.halo };
    }
    return style;
  } catch {
    return plain;
  }
}

/** Homes on a map. `frame` changes when the map should move to show all of them. */
export function Map({ pins, on = "", frame, onPick, onMove, className, name = "Map" }: { pins: Pin[]; on?: string; frame: string; onPick?: (id: string) => void; onMove?: (b: Bounds) => void; className?: string; name?: string }) {
  const box = useRef<HTMLDivElement>(null);
  const [map, setMap] = useState<{ map: maplibre.Map; lib: typeof maplibre } | null>(null);
  const { resolvedTheme } = useTheme();
  const ready = useReady();
  const dark = resolvedTheme === "dark";
  const pick = useEffectEvent((id: string) => onPick?.(id));
  const moved = useEffectEvent((b: Bounds) => onMove?.(b));

  useEffect(() => {
    if (!ready) return;
    let gone = false;
    let made: maplibre.Map | undefined;
    void (async () => {
      const [lib, style] = await Promise.all([import("maplibre-gl"), base(dark)]);
      if (gone || !box.current) return;
      made = new lib.Map({ container: box.current, style, bounds: MOROCCO, attributionControl: { compact: true }, cooperativeGestures: matchMedia("(pointer: coarse)").matches, dragRotate: false, pitchWithRotate: false, maxZoom: 16, minZoom: 4, fadeDuration: 100 });
      made.touchZoomRotate.disableRotation();
      made.addControl(new lib.NavigationControl({ showCompass: false }), "top-right");
      made.on("styleimagemissing", ({ id }) => made!.hasImage(id) || made!.addImage(id, { width: 1, height: 1, data: new Uint8Array(4) }));
      made.once("idle", () => box.current?.querySelector(".maplibregl-ctrl-attrib")?.classList.remove("maplibregl-compact-show"));
      made.on("moveend", (e) => {
        // Only when a person moved it, not when we did.
        if (!(e as { originalEvent?: unknown }).originalEvent) return;
        const b = made!.getBounds();
        moved({ north: b.getNorth(), south: b.getSouth(), east: b.getEast(), west: b.getWest() });
      });
      setMap({ map: made, lib });
    })();
    return () => {
      gone = true;
      made?.remove();
      setMap(null);
    };
  }, [ready, dark]);

  useEffect(() => {
    if (!map || !pins.length) return;
    const { lib } = map;
    const b = new lib.LngLatBounds();
    pins.forEach((p) => b.extend([p.lng, p.lat]));
    map.map.fitBounds(b, { padding: 70, maxZoom: pins.length === 1 ? 13.5 : 14, duration: matchMedia("(prefers-reduced-motion: reduce)").matches ? 0 : 900 });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- new pins alone do not move the map: `frame` says when
  }, [map, frame, pins.length > 0]);

  useEffect(() => {
    if (!map) return;
    const made = pins.map((p) => {
      const el = document.createElement(onPick ? "button" : "div");
      el.className = "pin ring-focus";
      el.textContent = p.text;
      el.dataset.id = p.id;
      el.setAttribute("aria-label", p.name);
      if (onPick) el.addEventListener("click", (e) => (e.stopPropagation(), pick(p.id)));
      return new map.lib.Marker({ element: el, anchor: "center" }).setLngLat([p.lng, p.lat]).addTo(map.map);
    });
    return () => made.forEach((m) => m.remove());
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `onPick` is only there or not
  }, [map, pins]);

  useEffect(() => {
    box.current?.querySelectorAll<HTMLElement>(".pin").forEach((el) => {
      const yes = String(el.dataset.id === on);
      el.dataset.on = yes;
      el.style.zIndex = yes === "true" ? "3" : "";
    });
  }, [on, map, pins]);

  return <div ref={box} role="region" aria-label={name} className={cn("size-full bg-panel", className)} />;
}
