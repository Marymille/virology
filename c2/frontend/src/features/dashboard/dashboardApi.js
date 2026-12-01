async function requestJSON(path, options) {
  let response;
  try {
    response = await fetch(path, options);
  } catch {
    throw new Error("Impossible de joindre le serveur Go sur 127.0.0.1:8080.");
  }

  let body;
  try {
    body = await response.json();
  } catch {
    if (response.status >= 500) {
      throw new Error("Le serveur Go est indisponible. Vérifie qu'il est démarré.");
    }
    throw new Error("Le serveur a renvoyé une réponse invalide.");
  }

  if (!response.ok) {
    throw new Error(body?.error || `Erreur HTTP ${response.status}`);
  }
  return body;
}

export async function getDashboardSnapshot() {
  const [state, agents, alerts, audit] = await Promise.all([
    requestJSON("/api/state"),
    requestJSON("/api/agents"),
    requestJSON("/api/alerts"),
    requestJSON("/api/audit"),
  ]);

  if (!state || !Array.isArray(agents) || !Array.isArray(alerts) || !Array.isArray(audit)) {
    throw new Error("Le serveur a renvoyé des données de tableau de bord invalides.");
  }

  return { state, agents, alerts, audit };
}

export function executeDemoCommand(command) {
  return requestJSON(`/api/command?command=${encodeURIComponent(command)}`);
}

export function simulateCapability(capability) {
  return requestJSON(
    `/api/simulate?capability=${encodeURIComponent(capability)}`,
    { method: "POST" },
  );
}

export function disableLaboratory() {
  return requestJSON("/api/kill-switch", { method: "POST" });
}
