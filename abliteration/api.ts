export const createTask = (sid: string, type: string, args: string[]) =>
  fetch("/api/task", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ sid, type, args }),
  });
