import { useId } from "react";

function EventPanel({ title, description, count, children, className = "" }) {
  const headingId = useId();

  return (
    <section className={`card data-card ${className}`} aria-labelledby={headingId}>
      <div className="data-card-heading">
        <div>
          <h3 id={headingId}>{title}</h3>
          <p>{description}</p>
        </div>
        <span className="count-badge" aria-label={`${count} éléments`}>{count}</span>
      </div>
      {children}
    </section>
  );
}

function EmptyState({ children }) {
  return <p className="empty-state">{children}</p>;
}

function formatTime(value) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("fr-FR", {
    dateStyle: "short",
    timeStyle: "short",
  }).format(date);
}

function ActivitySection({ agents, alerts, audit }) {
  return (
    <section className="section-block" id="activity" aria-labelledby="activity-title">
      <div className="section-heading">
        <div>
          <p className="eyebrow">OBSERVABILITÉ</p>
          <h2 id="activity-title">Activité récente</h2>
        </div>
        <span className="section-note">Actualisation automatique · 5 s</span>
      </div>

      <div className="data-grid">
        <EventPanel title="Agents" description="Agents de démonstration" count={agents.length}>
          {agents.length ? (
            <ul className="event-list">
              {agents.map((agent) => (
                <li className="agent-row" key={agent.id}>
                  <span
                    className={`agent-dot ${agent.status === "online" ? "online" : ""}`}
                    aria-hidden="true"
                  />
                  <span className="event-main">
                    <strong>{agent.id}</strong>
                    <small>{agent.kind}</small>
                  </span>
                  <span className="status-text">{agent.status}</span>
                </li>
              ))}
            </ul>
          ) : <EmptyState>Aucun agent à afficher.</EmptyState>}
        </EventPanel>

        <EventPanel
          title="Alertes synthétiques"
          description="Événements générés par simulation"
          count={alerts.length}
        >
          {alerts.length ? (
            <ul className="event-list">
              {alerts.map((alert, index) => (
                <li className="event-row" key={`${alert.rule}-${index}`}>
                  <span className="severity-dot" aria-hidden="true" />
                  <span className="event-main">
                    <strong>{alert.message}</strong>
                    <small>
                      {alert.rule}{alert.technique ? ` · ${alert.technique}` : ""}
                    </small>
                  </span>
                </li>
              ))}
            </ul>
          ) : <EmptyState>Aucune alerte. Lance une simulation pour en créer une.</EmptyState>}
        </EventPanel>

        <EventPanel
          className="audit-card"
          title="Journal d'audit"
          description="Historique des actions du laboratoire"
          count={audit.length}
        >
          {audit.length ? (
            <ul className="event-list">
              {[...audit].reverse().map((entry, index) => (
                <li className="audit-row" key={`${entry.time}-${index}`}>
                  <time className="audit-time" dateTime={entry.time}>
                    {formatTime(entry.time)}
                  </time>
                  <span className="event-main">
                    <strong>{entry.action}</strong>
                    <small>{entry.detail}</small>
                  </span>
                </li>
              ))}
            </ul>
          ) : <EmptyState>Aucun événement enregistré.</EmptyState>}
        </EventPanel>
      </div>
    </section>
  );
}

export default ActivitySection;
