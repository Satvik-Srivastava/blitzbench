import { useEffect, useState } from "react";
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid
} from "recharts";

function App() {
  const [data, setData] = useState([]);
  const [latest, setLatest] = useState({});

  useEffect(() => {
    const ws = new WebSocket("ws://localhost:8080/ws");

    ws.onmessage = (event) => {
      const msg = JSON.parse(event.data);

      setLatest(msg);

      setData((prev) => {
        const updated = [
          ...prev,
          {
            time: new Date().toLocaleTimeString(),
            rps: msg.rps || 0
          }
        ];

        return updated.slice(-30); // keep last 30 points
      });
    };

    return () => ws.close();
  }, []);

  return (
    <div style={{ padding: 30, fontFamily: "sans-serif" }}>
      <h1>🚀 BlitzBench Dashboard</h1>

      <div style={{ display: "flex", gap: 20 }}>
        <h3>Requests: {latest.total}</h3>
        <h3 style={{ color: "green" }}>Success: {latest.success}</h3>
        <h3 style={{ color: "red" }}>Fail: {latest.fail}</h3>
      </div>

      <h2>📈 RPS Live Graph</h2>

      <LineChart width={700} height={300} data={data}>
        <CartesianGrid strokeDasharray="3 3" />
        <XAxis dataKey="time" />
        <YAxis />
        <Tooltip />
        <Line type="monotone" dataKey="rps" stroke="#8884d8" />
      </LineChart>
    </div>
  );
}

export default App;