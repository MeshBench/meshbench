// untilTaken sends something again while it is refused, a few times and a
// moment apart, and answers with the last reply. A drawing refused part-way
// leaves the session with some of its parts, and what refused it is often a
// node that has not quite stopped. It gives up early once `wanted` says there
// is something newer to send.
export async function untilTaken<R extends { ok: boolean }>(send: () => Promise<R>, wanted: () => boolean, tries = 3, pause = 1000): Promise<R> {
  let r = await send();
  for (let i = 1; i < tries && !r.ok && wanted(); i++) {
    await new Promise(done => setTimeout(done, pause));
    if (wanted()) r = await send();
  }
  return r;
}
