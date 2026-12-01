import DashboardPage from "../features/dashboard/DashboardPage.jsx";
import { useDashboard } from "../features/dashboard/useDashboard.js";

function Brand() {
  return (
    <a className="brand" href="#overview" aria-label="Virology Lab, accueil">
      <span className="brand-mark" aria-hidden="true">V</span>
      <span>VIROLOGY <span className="brand-muted">/ LAB</span></span>
    </a>
  );
}

function App() {
  const dashboard = useDashboard();

  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">Passer au contenu</a>
      <aside className="sidebar" aria-label="Navigation du laboratoire">
        <Brand />
        <p className="sidebar-label">LABORATOIRE</p>
        <nav className="sidebar-nav" aria-label="Sections du tableau de bord">
          <a className="nav-link" href="#overview">
            <span aria-hidden="true">⌂</span>Vue d'ensemble
          </a>
          <a className="nav-link" href="#actions">
            <span aria-hidden="true">⌁</span>Actions de démo
          </a>
          <a className="nav-link" href="#activity">
            <span aria-hidden="true">▤</span>Activité récente
          </a>
          <a className="nav-link" href="#result">
            <span aria-hidden="true">◷</span>Dernier résultat
          </a>
        </nav>
        <div className="sidebar-note">
          <span className="note-icon" aria-hidden="true">i</span>
          <div>
            <strong>Mode simulation</strong>
            <p>Aucune action réelle n'est exécutée.</p>
          </div>
        </div>
      </aside>

      <main className="main-content" id="main-content" tabIndex="-1">
        <header className="topbar">
          <div className="breadcrumb">
            <span>LABORATOIRE</span>
            <strong>Vue d'ensemble</strong>
          </div>
          <div className="topbar-actions">
            <span className="local-badge">
              <span className="local-status-dot" aria-hidden="true" />
              Environnement local
            </span>
            <button
              aria-disabled={dashboard.refreshing || Boolean(dashboard.busy)}
              aria-label={dashboard.refreshing ? "Actualisation en cours" : "Actualiser les données"}
              className="refresh-button"
              onClick={dashboard.refresh}
              type="button"
            >
              <span aria-hidden="true">↻</span>
              {dashboard.refreshing ? "Actualisation…" : " Actualiser"}
            </button>
          </div>
        </header>
        <DashboardPage dashboard={dashboard} />
      </main>
    </div>
  );
}

export default App;
