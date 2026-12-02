import { createApp } from 'vue';
import App from './App.vue';
import './styles/main.css';
import './styles/neo.css';
import { initUiTheme } from './game/uiTheme';

initUiTheme();
createApp(App).mount('#app');
