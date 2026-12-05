import { getJson, scenarioThink } from './lib.js';

export const options = {
  scenarios: {
    spike: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '10s', target: 5 },
        { duration: '10s', target: 60 },
        { duration: '20s', target: 60 },
        { duration: '10s', target: 5 },
        { duration: '10s', target: 0 },
      ],
      gracefulRampDown: '10s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.2'],
  },
};

export default function () {
  getJson('/health');
  getJson('/customers?per_page=15&page=1');
  getJson('/benchmark/json');
  scenarioThink(0.05);
}
