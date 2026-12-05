import { getJson, scenarioThink } from './lib.js';

export const options = {
  scenarios: {
    load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 10 },
        { duration: '1m', target: 20 },
        { duration: '30s', target: 0 },
      ],
      gracefulRampDown: '10s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.05'],
    http_req_duration: ['p(95)<2000'],
  },
};

export default function () {
  getJson('/health');
  getJson('/customers?per_page=15&page=1');
  getJson('/customers/search?q=Customer&per_page=15');
  getJson('/benchmark/json');

  if (__ENV.INCLUDE_CPU === '1' && Math.random() < 0.05) {
    getJson('/benchmark/cpu');
  }

  scenarioThink(0.2);
}
