import { Alert, FormControl, FormControlLabel, Switch, Typography } from "@mui/material";
import { useCallback, useContext, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Node, NodeStatus, NodeType } from "../../../../api/dashboard";
import { DenseFilledTextField } from "../../../Common/StyledComponents";
import SettingForm from "../../../Pages/Setting/SettingForm";
import { NoMarginHelperText, SettingSection, SettingSectionContent } from "../../Settings/Settings";
import { NodeSettingContext } from "./NodeSettingWrapper";
const BasicInfoSection = () => {
  const { t } = useTranslation("dashboard");
  const { values, setNode } = useContext(NodeSettingContext);

  const onNameChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setNode((p: Node) => ({ ...p, name: e.target.value }));
    },
    [setNode],
  );

  const onWeightChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const weight = parseInt(e.target.value);
      setNode((p: Node) => ({ ...p, weight: isNaN(weight) ? 1 : weight }));
    },
    [setNode],
  );

  const onStatusChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setNode((p: Node) => ({
        ...p,
        status: e.target.checked ? NodeStatus.active : NodeStatus.suspended,
      }));
    },
    [setNode],
  );

  const isActive = useMemo(() => {
    return values.status === NodeStatus.active;
  }, [values.status]);

  return (
    <SettingSection>
      <Typography variant="h6" gutterBottom>
        {t("policy.basicInfo")}
      </Typography>
      <SettingSectionContent>
        {values.type === NodeType.master && (
          <SettingForm lgWidth={5}>
            <Alert severity="info">{t("node.thisIsMasterNodes")}</Alert>
          </SettingForm>
        )}
        <SettingForm lgWidth={5}>
          <FormControl fullWidth>
            <FormControlLabel
              disabled={values.type === NodeType.master}
              control={<Switch checked={isActive} onChange={onStatusChange} />}
              label={t("node.enableNode")}
            />
            <NoMarginHelperText>{t("node.enableNodeDes")}</NoMarginHelperText>
          </FormControl>
        </SettingForm>
        <SettingForm title={t("node.name")} lgWidth={5}>
          <FormControl fullWidth>
            <DenseFilledTextField required value={values.name} onChange={onNameChange} />
            <NoMarginHelperText>{t("node.nameNode")}</NoMarginHelperText>
          </FormControl>
        </SettingForm>
        <SettingForm title={t("node.loadBalancerRank")} lgWidth={5}>
          <FormControl fullWidth>
            <DenseFilledTextField
              type="number"
              slotProps={{
                htmlInput: {
                  inputProps: {
                    min: 1,
                  },
                },
              }}
              required
              value={values.weight}
              onChange={onWeightChange}
            />
            <NoMarginHelperText>{t("node.loadBalancerRankDes")}</NoMarginHelperText>
          </FormControl>
        </SettingForm>
      </SettingSectionContent>
    </SettingSection>
  );
};

export default BasicInfoSection;
