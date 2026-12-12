import { useTranslation } from "react-i18next";
import { Alert } from "@mui/material";
import { Control } from "../Signin/SignIn.tsx";

interface SignupNeededProps {
  email: string;
  control?: Control;
}

const SignupNeeded = ({ email, control }: SignupNeededProps) => {
  const { t } = useTranslation();
  return (
    <>
      <Alert severity={"warning"}>{t("login.accountNotFoundHint", { email: email })}</Alert>
      {control?.back}
    </>
  );
};

export default SignupNeeded;
