import { getJson, scenarioThink } from './lib.js';

export const options = {
  scenarios: {
    stress: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '20s', target: 20 },
        { duration: '40s', target: 50 },
        { duration: '20s', target: 80 },
        { duration: '20s', target: 0 },
      ],
      gracefulRampDown: '15s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.15'],
  },
};

export default function () {
  getJson('/health');
  getJson('/customers?per_page=25&page=1');
  getJson('/customers/search?q=customer&per_page=25');
  getJson('/benchmark/json');

  if (__ENV.INCLUDE_CPU === '1' && Math.random() < 0.02) {
    getJson('/benchmark/cpu');
  }

  scenarioThink(0.1);
}
