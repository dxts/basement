import assert from "node:assert/strict";
import { activeTask, TaskStatus } from "@cloudreve/sdk/jobs";

/** A real archive worker is listed and inspected through the job commands. */
export async function jobs(c) {
  await c.sdk.files.create(c.sdkRoot, "jobs", "folder");
  await c.run("touch", [c.path("jobs/member.txt")]);

  const job = (await c.run("archive create", [c.path("jobs/member.txt"), c.path("jobs/a.zip")]))
    .data;

  assert(job?.id && job?.type, "Archive creation must return a real task identity");

  let state;

  for (let attempt = 0; attempt < 240; attempt++) {
    state = await c.sdk.jobs.get(job.id, job.type);

    if (!activeTask(state)) {
      break;
    }

    await new Promise((resolve) => setTimeout(resolve, 250));
  }

  assert.equal(state.status, TaskStatus.completed, `Archive worker ended as ${state.status}`);

  const listing = (await c.run("job list", ["--category", "general"])).data;

  assert(listing.tasks.some((task) => task.id === job.id));
  c.prove("job list", "default", "Completed worker ID appears in the general category");

  const viewed = (await c.run("job view", [job.id, "--type", job.type])).data;

  assert.equal(viewed.id, job.id);
  assert.equal(viewed.status, TaskStatus.completed);
  c.prove("job view", "default", "Worker identity and completed state match the SDK");
}
