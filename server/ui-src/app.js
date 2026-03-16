import App from "./App.vue";
import router from "./router";
import { createApp } from "vue";
import mitt from "mitt";

import "./styles/globals.css";
import "bootstrap/dist/css/bootstrap.min.css";
import "./styles/bootstrap-overrides.css";
import "bootstrap-icons/font/bootstrap-icons.css";
import "bootstrap/dist/js/bootstrap.bundle.min.js";
import "vue-css-donut-chart/src/styles/main.css";

const app = createApp(App);

// Global event bus used to subscribe to websocket events
// such as message deletes, updates & truncation.
const eventBus = mitt();
app.provide("eventBus", eventBus);

app.use(router);
app.mount("#app");
