import type { Metadata } from "next";
import { Suspense } from "react";
import { StayPage } from "@/features/stay/stay";
import { homeNow } from "@/lib/server";

type Props = { params: Promise<{ id: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const home = await homeNow((await params).id);
  return home ? { title: `${home.title}, ${home.place}`, description: home.about.split("\n")[0] } : { title: "Home" };
}

export default async function Page({ params }: Props) {
  const { id } = await params;
  const home = await homeNow(id);
  return (
    <Suspense>
      <StayPage id={id} first={home} />
    </Suspense>
  );
}
