import SignInForm from "@/components/auth/SignInForm";
import { Metadata } from "next";

export const metadata: Metadata = {
  title: "Sign in | Crypto Ops",
  description: "Sign in to the crypto ops console (via API gateway).",
};

export default function SignIn() {
  return <SignInForm />;
}
