import StatusBadge from "../../components/StatusBadge.jsx";
import ActionsSection from "./ActionsSection.jsx";
import ActivitySection from "./ActivitySection.jsx";
import DemoDataPanel from "./DemoDataPanel.jsx";

function DashboardPage({ dashboard }) {
  const { snapshot, error, busy, result, announcement } = dashboard;
  const { state, agents, alerts, audit } = snapshot;
  const enabled = state?.enabled ?? false;
  const labStatus = state ? (enabled ? "Actif" : "Désactivé") : error ? "Indisponible" : "Connexion…";
  const agentStatus = state
    ? (state.connected ? "Connecté" : "Déconnecté")
    : error ? "Indisponible" : "Connexion…";

  return (
    <div className="page-shell">
      <section className="hero" id="overview" aria-labelledby="page-title">
        <div>
          <p className="eyebrow">TABLEAU DE BORD</p>
          <h1 id="page-title">Laboratoire de simulation</h1>
          <p className="hero-copy">
            État des agents fictifs, alertes et événements du laboratoire.
          </p>
        </div>
        <div className="status-group" aria-live="polite">
          <StatusBadge
            label="Laboratoire"
            value={labStatus}
            tone={enabled ? "green" : error ? "red" : "neutral"}
          />
          <StatusBadge
            label="Agent"
            value={agentStatus}
            tone={state?.connected ? "green" : error ? "red" : "neutral"}
          />
        </div>
      </section>

      {error && (
        <div className="error-banner" role="alert">
          <strong>Erreur de communication</strong>
          <span>{error}</span>
        </div>
      )}

      <div className="sr-only" role="status" aria-live="polite" aria-atomic="true">
        {announcement}
      </div>

      <ActionsSection
        busy={busy}
        enabled={enabled}
        onRunDemoCommand={dashboard.runDemoCommand}
        onSimulate={dashboard.simulate}
      />

      <ActivitySection agents={agents} alerts={alerts} audit={audit} />

      <section className="result-card" id="result" aria-labelledby="result-title">
        <div>
          <p className="eyebrow">DERNIÈRE ACTION</p>
          <h2 id="result-title">Résultat</h2>
        </div>
        {result ? (
          <pre>{JSON.stringify(
            result.sampleData
              ? { ok: result.ok, data: result.data }
              : result,
            null,
            2,
          )}</pre>
        ) : (
          <p className="empty-state result-empty">Les résultats apparaîtront ici.</p>
        )}
      </section>

      <DemoDataPanel sampleData={result?.sampleData} />

      <footer className="footer">
        <p>Laboratoire local · Données et événements de démonstration</p>
        <button
          aria-disabled={Boolean(busy)}
          className="danger-button"
          disabled={!enabled}
          onClick={dashboard.stopLaboratory}
          type="button"
        >
          {busy === "Désactivation du laboratoire"
            ? "Désactivation…"
            : "Désactiver le laboratoire"}
        </button>
      </footer>
    </div>
  );
}

export default DashboardPage;
