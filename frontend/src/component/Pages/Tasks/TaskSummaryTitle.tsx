import { styled, Typography } from "@mui/material";
import { Trans, useTranslation } from "react-i18next";
import { FileType } from "../../../api/explorer.ts";
import { TaskSummary, TaskType } from "../../../api/workflow.ts";
import { useAppDispatch, useAppSelector } from "../../../redux/hooks.ts";
import { newMyUri } from "../../../util/uri.ts";
import FileBadge from "../../FileManager/FileBadge.tsx";

export interface TaskSummaryTitleProps {
  type: string;
  summary?: TaskSummary;
}

const StyledFileBadge = styled(FileBadge)(() => ({
  paddingLeft: 8,
  paddingRight: 8,
  marginLeft: 4,
  marginRight: 4,
  maxWidth: "200px",
}));

const TaskSummaryTitle = ({ type, summary }: TaskSummaryTitleProps) => {
  const { t } = useTranslation();
  const _dispatch = useAppDispatch();
  const policyOption = useAppSelector((state) => state.globalState.policyOptionCache);

  switch (type) {
    case TaskType.create_archive:
      return (
        <Trans
          i18nKey="setting.createArchiveTo"
          components={[
            <span key={0}>
              {summary?.props.src_multiple?.slice(0, 3).map((src) => (
                <StyledFileBadge
                  key={src}
                  component="span"
                  variant={"outlined"}
                  simplifiedFile={{
                    type: FileType.file,
                    path: src,
                  }}
                />
              ))}
            </span>,
            <StyledFileBadge
              key={1}
              component="span"
              variant={"outlined"}
              simplifiedFile={{
                type: FileType.file,
                path: summary?.props.dst ? summary?.props.dst : newMyUri("").toString(),
              }}
            />,
          ]}
          values={{
            more: (summary?.props.src_multiple?.length ?? 0) > 3 ? "..." : "",
          }}
        />
      );
    case TaskType.import:
      return (
        <Trans
          i18nKey="setting.importFileTo"
          values={{
            policy:
              summary?.props.dst_policy_name ||
              (policyOption
                ? policyOption.find((p) => p.id == summary?.props.dst_policy_id)?.name ?? "Unknown"
                : "Unknown"),
          }}
          components={[
            <StyledFileBadge
              key={0}
              component="span"
              variant={"outlined"}
              simplifiedFile={{
                type: FileType.folder,
                path: summary?.props.dst ? summary?.props.dst : newMyUri("").toString(),
              }}
            />,
          ]}
        />
      );
    case TaskType.full_text_rebuild:
      return (
        <Typography variant={"inherit"} component={"div"}>
          {t("setting.rebuildFTSIndex", {
            total: summary?.props.total ?? "-",
          })}
        </Typography>
      );
    default:
      return (
        <Trans
          i18nKey="setting.extractFileTo"
          components={[
            <StyledFileBadge
              key={0}
              component="span"
              variant={"outlined"}
              simplifiedFile={{
                type: FileType.file,
                path: summary?.props.src ? summary?.props.src : newMyUri("").toString(),
              }}
            />,
            <StyledFileBadge
              key={1}
              component="span"
              variant={"outlined"}
              simplifiedFile={{
                type: FileType.folder,
                path: summary?.props.dst ? summary?.props.dst : newMyUri("").toString(),
              }}
            />,
          ]}
          values={{
            more: (summary?.props.src_multiple?.length ?? 0) > 3 ? "..." : "",
          }}
        />
      );
  }
};

export default TaskSummaryTitle;
