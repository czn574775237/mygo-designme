import { render } from '@solidjs/web';
import './fonts.css';
import './tokens.css';
import './app.css';
import App from './app';

render(() => <App />, document.getElementById('root')!);
