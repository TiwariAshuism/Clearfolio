import { redirect } from "next/navigation";

export default function Home() {
  // This repo's "home" is the crypto ops hub.
  redirect("/ops");
}
