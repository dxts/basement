import {
  Box,
  Collapse,
  FormControl,
  FormControlLabel,
  Stack,
  Switch,
  Typography,
} from "@mui/material";
import { useCallback, useContext, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { GroupEnt } from "../../../../api/dashboard";
import { GroupPermission } from "../../../../api/user";
import Boolset from "../../../../util/boolset";
import SizeInput from "../../../Common/SizeInput";
import { DenseFilledTextField } from "../../../Common/StyledComponents";
import SettingForm from "../../../Pages/Setting/SettingForm";
import { NoMarginHelperText, SettingSection, SettingSectionContent } from "../../Settings/Settings";
import { AnonymousGroupID } from "../GroupRow";
import { GroupSettingContext } from "./GroupSettingWrapper";

const FileManagementSection = () => {
  const { t } = useTranslation("dashboard");
  const { values, setGroup } = useContext(GroupSettingContext);

  const permission = useMemo(() => {
    return new Boolset(values.permissions ?? "");
  }, [values.permissions]);

  const onAllowWabDAVChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        permissions: new Boolset(p.permissions).set(GroupPermission.webdav, e.target.checked).toString(),
      }));
    },
    [setGroup],
  );

  const onAllowWabDAVProxyChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        permissions: new Boolset(p.permissions).set(GroupPermission.webdav_proxy, e.target.checked).toString(),
      }));
    },
    [setGroup],
  );

  const onWabDAVReadOnlyChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        permissions: new Boolset(p.permissions).set(GroupPermission.webdav_read_only, e.target.checked).toString(),
      }));
    },
    [setGroup],
  );

  const onAllowCompressTaskChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        permissions: new Boolset(p.permissions).set(GroupPermission.archive_task, e.target.checked).toString(),
      }));
    },
    [setGroup],
  );

  const onCompressSizeChange = useCallback(
    (e: number) => {
      setGroup((p: GroupEnt) => ({ ...p, settings: { ...p.settings, compress_size: e ? e : undefined } }));
    },
    [setGroup],
  );

  const onDecompressSizeChange = useCallback(
    (e: number) => {
      setGroup((p: GroupEnt) => ({ ...p, settings: { ...p.settings, decompress_size: e ? e : undefined } }));
    },
    [setGroup],
  );

  const onAllowAdvanceDeleteChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        permissions: new Boolset(p.permissions).set(GroupPermission.advance_delete, e.target.checked).toString(),
      }));
    },
    [setGroup],
  );

  const onMigratePolicyChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        permissions: new Boolset(p.permissions).set(GroupPermission.relocate, e.target.checked).toString(),
      }));
    },
    [setGroup],
  );

  const onMaxWalkedFilesChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        settings: { ...p.settings, max_walked_files: parseInt(e.target.value) ? parseInt(e.target.value) : undefined },
      }));
    },
    [setGroup],
  );

  const onTrashBinDurationChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setGroup((p: GroupEnt) => ({
        ...p,
        settings: { ...p.settings, trash_retention: parseInt(e.target.value) ? parseInt(e.target.value) : undefined },
      }));
    },
    [setGroup],
  );

  return (
    <SettingSection>
      <Typography variant="h6" gutterBottom>
        {t("group.fileManagement")}
      </Typography>
      <SettingSectionContent>
        {values?.id != AnonymousGroupID && (
          <>
            <SettingForm lgWidth={5}>
              <FormControl fullWidth>
                <FormControlLabel
                  control={
                    <Switch checked={permission.enabled(GroupPermission.webdav)} onChange={onAllowWabDAVChange} />
                  }
                  label={t("group.allowWabDAV")}
                />
                <NoMarginHelperText>{t("group.allowWabDAVDes")}</NoMarginHelperText>
              </FormControl>
            </SettingForm>
            <Collapse in={permission.enabled(GroupPermission.webdav)} unmountOnExit>
              <SettingForm lgWidth={5}>
                <FormControl fullWidth>
                  <FormControlLabel
                    control={
                      <Switch
                        checked={permission.enabled(GroupPermission.webdav_proxy)}
                        onChange={onAllowWabDAVProxyChange}
                      />
                    }
                    label={t("group.allowWabDAVProxy")}
                  />
                  <NoMarginHelperText>{t("group.allowWabDAVProxyDes")}</NoMarginHelperText>
                </FormControl>
              </SettingForm>
              <SettingForm lgWidth={5}>
                <FormControl fullWidth>
                  <FormControlLabel
                    control={
                      <Switch
                        checked={permission.enabled(GroupPermission.webdav_read_only)}
                        onChange={onWabDAVReadOnlyChange}
                      />
                    }
                    label={t("group.wabDAVReadOnly")}
                  />
                  <NoMarginHelperText>{t("group.wabDAVReadOnlyDes")}</NoMarginHelperText>
                </FormControl>
              </SettingForm>
            </Collapse>
            <SettingForm lgWidth={5}>
              <FormControl fullWidth>
                <FormControlLabel
                  control={
                    <Switch
                      checked={permission.enabled(GroupPermission.relocate)}
                      onChange={onMigratePolicyChange}
                    />
                  }
                  label={t("group.migratePolicy")}
                />
                <NoMarginHelperText>{t("group.migratePolicyDes")}</NoMarginHelperText>
              </FormControl>
            </SettingForm>
            <SettingForm lgWidth={5}>
              <FormControl fullWidth>
                <FormControlLabel
                  control={
                    <Switch
                      checked={permission.enabled(GroupPermission.archive_task)}
                      onChange={onAllowCompressTaskChange}
                    />
                  }
                  label={t("group.compressTask")}
                />
                <NoMarginHelperText>{t("group.compressTaskDes")}</NoMarginHelperText>
              </FormControl>
            </SettingForm>
            <Collapse in={permission.enabled(GroupPermission.archive_task)} unmountOnExit>
              <Stack spacing={3}>
                <SettingForm title={t("group.compressSize")} lgWidth={5}>
                  <FormControl fullWidth>
                    <SizeInput
                      variant={"outlined"}
                      required
                      value={values.settings?.compress_size ?? 0}
                      onChange={onCompressSizeChange}
                    />
                    <NoMarginHelperText>{t("group.compressSizeDes")}</NoMarginHelperText>
                  </FormControl>
                </SettingForm>
                <SettingForm title={t("group.decompressSize")} lgWidth={5}>
                  <FormControl fullWidth>
                    <SizeInput
                      variant={"outlined"}
                      required
                      value={values.settings?.decompress_size ?? 0}
                      onChange={onDecompressSizeChange}
                    />
                    <NoMarginHelperText>{t("group.decompressSizeDes")}</NoMarginHelperText>
                  </FormControl>
                </SettingForm>
              </Stack>
            </Collapse>
            <SettingForm lgWidth={5}>
              <FormControl fullWidth>
                <FormControlLabel
                  control={
                    <Switch
                      checked={permission.enabled(GroupPermission.advance_delete)}
                      onChange={onAllowAdvanceDeleteChange}
                    />
                  }
                  label={t("group.advanceDelete")}
                />
                <NoMarginHelperText>{t("group.advanceDeleteDes")}</NoMarginHelperText>
              </FormControl>
            </SettingForm>
            <SettingForm lgWidth={5}>
              <FormControl fullWidth>
                <FormControlLabel
                  control={
                    <Switch
                      checked={!!values.settings?.allow_select_node}
                      onChange={(e) =>
                        setGroup((p: GroupEnt) => ({
                          ...p,
                          settings: { ...p.settings, allow_select_node: e.target.checked ? true : undefined },
                        }))
                      }
                    />
                  }
                  label={
                    <Box sx={{ display: "flex", alignItems: "center" }}>
                      {t("group.allowSelectNode")}
                    </Box>
                  }
                />
                <NoMarginHelperText>{t("group.allowSelectNodeDes")}</NoMarginHelperText>
              </FormControl>
            </SettingForm>
          </>
        )}

        <SettingForm title={t("group.maxWalkedFiles")} lgWidth={5}>
          <FormControl fullWidth>
            <DenseFilledTextField
              required
              slotProps={{
                htmlInput: {
                  type: "number",
                  min: 1,
                },
              }}
              value={values.settings?.max_walked_files ?? 0}
              onChange={onMaxWalkedFilesChange}
            />
            <NoMarginHelperText>{t("group.maxWalkedFilesDes")}</NoMarginHelperText>
          </FormControl>
        </SettingForm>
        {values?.id != AnonymousGroupID && (
          <SettingForm title={t("group.trashBinDuration")} lgWidth={5}>
            <FormControl fullWidth>
              <DenseFilledTextField
                required
                slotProps={{
                  htmlInput: {
                    type: "number",
                    min: 1,
                  },
                }}
                value={values.settings?.trash_retention ?? 0}
                onChange={onTrashBinDurationChange}
              />
              <NoMarginHelperText>{t("group.trashBinDurationDes")}</NoMarginHelperText>
            </FormControl>
          </SettingForm>
        )}
      </SettingSectionContent>
    </SettingSection>
  );
};

export default FileManagementSection;
