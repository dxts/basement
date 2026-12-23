use crate::models::common::PaginationResults;
use serde::{Deserialize, Serialize};

/// Task status
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum TaskStatus {
    Queued,
    Processing,
    Suspending,
    Error,
    Canceled,
    Completed,
}

/// Task type
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum TaskType {
    CreateArchive,
    ExtractArchive,
    Relocate,
    #[serde(rename = "media_meta")]
    MediaMetadata,
    EntityRecycleRoutine,
    ExplicitEntityRecycle,
    UploadSentinelCheck,
    Import,
}

/// Task response
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct TaskResponse {
    pub created_at: String,
    pub updated_at: String,
    pub id: String,
    pub status: String,
    #[serde(rename = "type")]
    pub task_type: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub node: Option<NodeSummary>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub summary: Option<TaskSummary>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub error: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub error_history: Option<Vec<String>>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub duration: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub resume_time: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub retry_count: Option<i32>,
}

/// Task summary
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct TaskSummary {
    #[serde(skip_serializing_if = "Option::is_none")]
    pub phase: Option<String>,
    pub props: TaskProps,
}

/// Task properties
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct TaskProps {
    #[serde(skip_serializing_if = "Option::is_none")]
    pub src: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub src_str: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub dst: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub src_multiple: Option<Vec<String>>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub dst_policy_id: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub failed: Option<i32>,
}

/// Node summary
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct NodeSummary {
    pub id: String,
    pub name: String,
    #[serde(rename = "type")]
    pub node_type: NodeTypes,
    pub capabilities: String,
}

/// Node types
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum NodeTypes {
    Master,
}

/// Archive workflow service
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ArchiveWorkflowService {
    pub src: Vec<String>,
    pub dst: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub preferred_node_id: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub encoding: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub password: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub file_mask: Option<Vec<String>>,
}

/// Relocate workflow service
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RelocateWorkflowService {
    pub src: Vec<String>,
    pub dst_policy_id: String,
}

/// Import workflow service
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ImportWorkflowService {
    pub src: String,
    pub dst: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub extract_media_meta: Option<bool>,
    pub user_id: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub recursive: Option<bool>,
    pub policy_id: i32,
}

/// List task service
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ListTaskService {
    pub page_size: i32,
    pub category: ListTaskCategory,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub next_page_token: Option<String>,
}

/// List task category
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum ListTaskCategory {
    General,
}

/// Task list response
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct TaskListResponse {
    pub tasks: Vec<TaskResponse>,
    pub pagination: PaginationResults,
}

/// Node capability constants
pub mod node_capability {
    pub const NONE: i32 = 0;
    pub const CREATE_ARCHIVE: i32 = 1;
    pub const EXTRACT_ARCHIVE: i32 = 2;
}
