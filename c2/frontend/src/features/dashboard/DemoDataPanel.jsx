function DemoDataPanel({ sampleData }) {
  if (!sampleData) return null;

  return (
    <section className="sample-panel" aria-labelledby="sample-title">
      <div className="sample-heading">
        <div>
          <p className="eyebrow">FICHIER FICTIF</p>
          <h2 id="sample-title">{sampleData.title}</h2>
          <p>{sampleData.description}</p>
        </div>
        <code>{sampleData.fileName}</code>
      </div>
      <dl className="sample-records">
        {sampleData.records.map((record) => (
          <div className="sample-record" key={record.label}>
            <dt>{record.label}</dt>
            <dd>{record.value}</dd>
          </div>
        ))}
      </dl>
      <p className="sample-disclaimer">
        Échantillon de démonstration statique. Aucun fichier réel n'a été consulté.
      </p>
    </section>
  );
}

export default DemoDataPanel;
