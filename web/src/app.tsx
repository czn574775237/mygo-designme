import { createSignal } from 'solid-js';
import StatusPill from './components/status-pill';

const styles = ['blueprint', 'soft', 'studio'];
const modes = ['light', 'dark'];

export default function App() {
  const [style, setStyle] = createSignal('soft');
  const [mode, setMode] = createSignal('light');

  return (
    <div class="app" data-style={style()} data-mode={mode()}>
      <header>
        <strong>designme · web</strong>
        <nav>
          {styles.map((s) => (
            <button class={{ on: style() === s }} onClick={() => setStyle(s)}>
              {s}
            </button>
          ))}
        </nav>
        <nav>
          {modes.map((m) => (
            <button class={{ on: mode() === m }} onClick={() => setMode(m)}>
              {m}
            </button>
          ))}
        </nav>
      </header>
      <main>
        <div class="stage">
          <StatusPill />
        </div>
      </main>
    </div>
  );
}
