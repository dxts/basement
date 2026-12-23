//! Local policy upload implementation: chunks go directly to the Cloudreve server

use crate::uploader::chunk::ChunkInfo;
use crate::uploader::session::UploadSession;
use anyhow::{Context, Result};
use bytes::Bytes;
use cloudreve_api::Client as CrClient;
use cloudreve_api::api::ExplorerApi;
use futures::Stream;
use reqwest::Body;
use std::io;
use std::sync::Arc;
use tracing::debug;

/// Upload a chunk for Local policy (via Cloudreve API) with generic stream
pub async fn upload_chunk_generic<S>(
    cr_client: &Arc<CrClient>,
    chunk: &ChunkInfo,
    stream: S,
    session: &UploadSession,
) -> Result<Option<String>>
where
    S: Stream<Item = Result<Bytes, io::Error>> + Send + Sync + Unpin + 'static,
{
    upload_chunk_local_generic(cr_client, chunk, stream, session).await
}

/// Upload chunk to local Cloudreve server using streaming body
async fn upload_chunk_local_generic<S>(
    cr_client: &Arc<CrClient>,
    chunk: &ChunkInfo,
    stream: S,
    session: &UploadSession,
) -> Result<Option<String>>
where
    S: Stream<Item = Result<Bytes, io::Error>> + Send + Sync + Unpin + 'static,
{
    debug!(
        target: "uploader::local",
        chunk = chunk.index,
        size = chunk.size,
        session_id = session.session_id(),
        "Uploading chunk to Cloudreve (streaming)"
    );

    let body = Body::wrap_stream(stream);

    cr_client
        .upload_chunk_stream(session.session_id(), chunk.index, chunk.size, body)
        .await
        .context("failed to upload chunk")?;

    Ok(None)
}
