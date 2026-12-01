export default function Dashboard() {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [taskType, setTaskType] = useState("keylog");

  const refresh = () =>
    fetch("/api/sessions").then((r) => r.json()).then(setSessions);

  useEffect(() => {
    refresh();
    const t = setInterval(refresh, 5000); // live
    return () => clearInterval(t);
  }, []);

  return (
    <main>
      <h1>s0p0wn3d</h1>
      <table aria-label="agents">
        <thead><tr><th>Session</th><th>Host</th><th>User</th><th>Seen</th><th/></tr></thead>
        <tbody>
          {sessions.map((s) => (
            <tr key={s.sid}>
              <td>{s.sid}</td><td>{s.host}</td><td>{s.user}</td><td>{s.last_seen}</td>
              <td><TaskForm sid={s.sid} /></td>
            </tr>
          ))}
        </tbody>
      </table>
    </main>
  );
}
