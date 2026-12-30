import { AirVent, Baby, BedDouble, Briefcase, Building2, Car, Coffee, CookingPot, Flame, Flower2, Heater, Home, type LucideIcon, Mountain, PawPrint, Sun, Tent, TentTree, TreePalm, WashingMachine, Waves, WavesLadder } from "lucide-react";
import type { TripState } from "@/lib/types";

export const perks: Record<string, { name: string; icon: LucideIcon }> = {
  POOL: { name: "Pool", icon: WavesLadder },
  KITCHEN: { name: "Kitchen", icon: CookingPot },
  TERRACE: { name: "Terrace", icon: Sun },
  BREAKFAST: { name: "Breakfast", icon: Coffee },
  SEA_VIEW: { name: "Sea view", icon: Waves },
  AIRCON: { name: "Air conditioning", icon: AirVent },
  HEATING: { name: "Heating", icon: Heater },
  FIREPLACE: { name: "Fireplace", icon: Flame },
  HAMMAM: { name: "Hammam", icon: BedDouble },
  GARDEN: { name: "Garden or courtyard", icon: Flower2 },
  WASHER: { name: "Washing machine", icon: WashingMachine },
  PARKING: { name: "Parking", icon: Car },
  PETS: { name: "Pets welcome", icon: PawPrint },
  CRIB: { name: "Crib", icon: Baby },
};
export const kinds: Record<string, { one: string; many: string; icon: LucideIcon }> = {
  RIAD: { one: "Riad", many: "Riads", icon: TreePalm },
  HOUSE: { one: "House", many: "Houses", icon: Home },
  FLAT: { one: "Flat", many: "Flats", icon: Building2 },
  CAMP: { one: "Desert camp", many: "Camps", icon: Tent },
  CABIN: { one: "Cabin", many: "Cabins", icon: TentTree },
};
export const themes: { id: string; name: string; icon: LucideIcon }[] = [
  { id: "OLD_TOWN", name: "Old towns", icon: TreePalm },
  { id: "SEA", name: "By the sea", icon: Waves },
  { id: "DESERT", name: "Desert", icon: Tent },
  { id: "MOUNTAINS", name: "Mountains", icon: Mountain },
  { id: "POOL", name: "With a pool", icon: WavesLadder },
  { id: "WORK", name: "Good for work", icon: Briefcase },
];

/** Every town in Morocco is known for a colour. Its door wears it. */
export type Tone = { wood: string; line: string; stud: string; look: 0 | 1 | 2 };
export const tones: Record<string, Tone> = {
  Marrakech: { wood: "#a8432f", line: "#7c2c1d", stud: "#f0c98a", look: 0 },
  Chefchaouen: { wood: "#2f62c4", line: "#1f458f", stud: "#cfe0ff", look: 1 },
  Essaouira: { wood: "#2a86a8", line: "#1b627d", stud: "#f3fbff", look: 2 },
  Fes: { wood: "#17704f", line: "#0c5139", stud: "#eccb7f", look: 0 },
  Merzouga: { wood: "#c9742c", line: "#97521a", stud: "#ffe3b8", look: 1 },
  Taghazout: { wood: "#1d9a8c", line: "#107267", stud: "#e2fff8", look: 2 },
  Imlil: { wood: "#6d4a33", line: "#4b3120", stud: "#dcb98f", look: 0 },
  Ifrane: { wood: "#43594b", line: "#2d4035", stud: "#d9e6dc", look: 2 },
  Casablanca: { wood: "#39434c", line: "#252d34", stud: "#d7b66c", look: 1 },
};
export const toneOf = (town: string) => tones[town] ?? tones.Fes!;
/** A home that is known for its door has that door: the riad with the green door is green, also in red Marrakech. */
export function doorOf(town: string, home = ""): Tone {
  const own = toneOf(town);
  if (/green door/i.test(home)) return { ...tones.Fes!, look: own.look };
  if (/pink/i.test(home)) return { wood: "#cf6a78", line: "#a34a58", stud: "#ffe1e0", look: own.look };
  if (/blue door|blue steps/i.test(home)) return tones.Chefchaouen!;
  return own;
}

export const states: Record<TripState, { name: string; tone: "good" | "wait" | "off" }> = {
  ASKED: { name: "Waiting for the host", tone: "wait" },
  HELD: { name: "Reserved, not paid yet", tone: "wait" },
  CONFIRMED: { name: "Booked", tone: "good" },
  DONE: { name: "Finished", tone: "off" },
  DECLINED: { name: "The host said no", tone: "off" },
  EXPIRED: { name: "Ran out of time", tone: "off" },
  CANCELLED: { name: "Cancelled", tone: "off" },
  BLOCKED: { name: "Kept for the host", tone: "off" },
};

export const noise = (db: number) => (db <= 22 ? "A forest without wind" : db <= 30 ? "A quiet library" : db <= 35 ? "A fridge in the next room" : "A calm street");
export const speed = (mbps: number) => (mbps === 0 ? "No wifi here" : mbps >= 100 ? "Many calls at once" : mbps >= 40 ? "Good for video calls" : "Fine for mail and music");
export const stairs = (n: number) => (n === 0 ? "Straight in from the street" : n <= 15 ? "One floor or less" : n <= 30 ? "About two floors" : "Travel light");
export const towns = Object.keys(tones);
