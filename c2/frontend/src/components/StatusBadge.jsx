function StatusBadge({ label, value, tone }) {
  return (
    <div className="status-badge">
      <span className="status-label">{label}</span>
      <strong>
        <span className={`status-indicator ${tone}`} aria-hidden="true" />
        {value}
      </strong>
    </div>
  );
}

export default StatusBadge;
