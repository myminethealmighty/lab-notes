import { getJson, scenarioThink } from './lib.js';

export const options = {
  scenarios: {
    endurance: {
      executor: 'constant-vus',
      vus: 8,
      duration: '5m',
      gracefulStop: '15s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.1'],
  },
};

export default function () {
  getJson('/health');
  getJson('/customers?per_page=15&page=1');
  getJson('/customers/search?q=Customer&per_page=15');
  getJson('/benchmark/json');
  scenarioThink(0.25);
}
