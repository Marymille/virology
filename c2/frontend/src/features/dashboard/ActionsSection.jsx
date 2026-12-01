import simulatedCommands from "./simulatedCommands.js";

const demoCommands = [
  { id: "status", label: "État", description: "Vérifier l'agent" },
  { id: "heartbeat", label: "Heartbeat", description: "Tester la connexion" },
  { id: "get_demo_log", label: "Journal de démo", description: "Lire le journal fictif" },
];

function ActionsSection({ enabled, busy, onRunDemoCommand, onSimulate }) {
  const unavailable = !enabled;

  return (
    <section className="section-block" id="actions" aria-labelledby="actions-title">
      <div className="section-heading">
        <div>
          <p className="eyebrow">ACTIONS</p>
          <h2 id="actions-title">Contrôles du laboratoire</h2>
        </div>
        <span className="section-note">Commandes de démonstration uniquement</span>
      </div>

      <div className="control-grid">
        <section className="card command-card" aria-labelledby="agent-commands-title">
          <div className="card-heading">
            <span className="icon-tile" aria-hidden="true">↗</span>
            <div>
              <h3 id="agent-commands-title">Vérifier l'agent</h3>
              <p>Commandes autorisées par le laboratoire</p>
            </div>
          </div>
          <div className="command-list" aria-busy={Boolean(busy)}>
            {demoCommands.map((command) => (
              <button
                aria-disabled={Boolean(busy)}
                className="command-button"
                disabled={!enabled}
                key={command.id}
                onClick={() => onRunDemoCommand(command)}
                type="button"
              >
                <span>
                  {command.label}
                  <small>{command.description}</small>
                </span>
                <span className="button-arrow" aria-hidden="true">→</span>
              </button>
            ))}
          </div>
        </section>

        <section className="card simulation-card" aria-labelledby="simulations-title">
          <div className="card-heading">
            <span className="icon-tile" aria-hidden="true">✳</span>
            <div>
              <h3 id="simulations-title">Scénarios simulés</h3>
              <p>Chaque bouton ajoute une alerte fictive, sans action réelle</p>
            </div>
          </div>
          <div
            className="scenario-list"
            role="group"
            aria-labelledby="simulations-title"
            aria-busy={Boolean(busy)}
          >
            {simulatedCommands.map((command) => {
              const label = `Simulation ${command.alias}`;
              return (
                <button
                  aria-disabled={Boolean(busy)}
                  aria-describedby={`scenario-${command.alias}-description`}
                  className="scenario-button"
                  disabled={!enabled}
                  key={command.alias}
                  onClick={() => onSimulate(command)}
                  type="button"
                >
                  <span className="scenario-command">{command.alias}</span>
                  <span className="scenario-label" id={`scenario-${command.alias}-description`}>
                    {command.label}
                  </span>
                  <span className="scenario-run">
                    {busy === label ? "En cours…" : "Simuler"}
                  </span>
                </button>
              );
            })}
          </div>
          <p className="safety-note">
            Ces boutons utilisent uniquement le générateur d'événements synthétiques.
          </p>
        </section>
      </div>
    </section>
  );
}

export default ActionsSection;
