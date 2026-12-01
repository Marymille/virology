import { useCallback, useEffect, useState } from "react";
import {
  disableLaboratory,
  executeDemoCommand,
  getDashboardSnapshot,
  simulateCapability,
} from "./dashboardApi.js";

const initialSnapshot = {
  state: null,
  agents: [],
  alerts: [],
  audit: [],
};

function messageOf(error) {
  return error instanceof Error ? error.message : "Une erreur inattendue est survenue.";
}

export function useDashboard() {
  const [snapshot, setSnapshot] = useState(initialSnapshot);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState("");
  const [refreshing, setRefreshing] = useState(false);
  const [result, setResult] = useState(null);
  const [announcement, setAnnouncement] = useState("");

  const refresh = useCallback(async () => {
    if (busy || refreshing) return;
    setRefreshing(true);
    try {
      setSnapshot(await getDashboardSnapshot());
      setError("");
    } catch (requestError) {
      setError(messageOf(requestError));
    } finally {
      setRefreshing(false);
    }
  }, [busy, refreshing]);

  useEffect(() => {
    let disposed = false;
    let timeout;

    const poll = async () => {
      try {
        const nextSnapshot = await getDashboardSnapshot();
        if (!disposed) {
          setSnapshot(nextSnapshot);
          setError("");
        }
      } catch (requestError) {
        if (!disposed) setError(messageOf(requestError));
      }

      if (!disposed) timeout = window.setTimeout(poll, 5000);
    };

    poll();
    return () => {
      disposed = true;
      window.clearTimeout(timeout);
    };
  }, []);

  const perform = useCallback(async (label, action) => {
    if (busy) return;

    setBusy(label);
    setError("");
    setAnnouncement(`${label} en cours.`);
    try {
      setResult(await action());
      setAnnouncement(`${label} terminé. Le résultat est disponible.`);
    } catch (requestError) {
      const message = messageOf(requestError);
      setError(message);
      setResult({ error: message });
      setAnnouncement(`${label} a échoué.`);
    }

    try {
      setSnapshot(await getDashboardSnapshot());
    } catch (requestError) {
      setError(messageOf(requestError));
    } finally {
      setBusy("");
    }
  }, [busy]);

  const runDemoCommand = useCallback((command) => {
    perform(command.id, () => executeDemoCommand(command.id));
  }, [perform]);

  const simulate = useCallback((command) => {
    perform(`Simulation ${command.alias}`, async () => {
      const response = await simulateCapability(command.capability);
      return { ...response, sampleData: command.sampleData };
    });
  }, [perform]);

  const stopLaboratory = useCallback(() => {
    if (busy) return;
    if (!window.confirm("Désactiver le laboratoire jusqu'au redémarrage du serveur ?")) {
      return;
    }
    perform("Désactivation du laboratoire", disableLaboratory);
  }, [busy, perform]);

  return {
    snapshot,
    error,
    busy,
    refreshing,
    result,
    announcement,
    refresh,
    runDemoCommand,
    simulate,
    stopLaboratory,
  };
}
