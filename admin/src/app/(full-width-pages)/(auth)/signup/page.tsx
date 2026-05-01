import SignUpForm from "@/components/auth/SignUpForm";
import { Metadata } from "next";

export const metadata: Metadata = {
  title: "Register | Crypto Ops",
  description: "Register a user in user-service via the API gateway.",
};

export default function SignUp() {
  return <SignUpForm />;
}
