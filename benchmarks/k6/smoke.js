import { check } from 'k6';
import { getJson, scenarioThink } from './lib.js';

export const options = {
  scenarios: {
    smoke: {
      executor: 'constant-vus',
      vus: 1,
      duration: '20s',
      gracefulStop: '5s',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.05'],
    checks: ['rate>0.95'],
  },
};

export default function () {
  const health = getJson('/health');
  check(health, {
    'health ok body': (r) => {
      try {
        const body = r.json();
        return body && body.status === 'ok';
      } catch (e) {
        return false;
      }
    },
  });

  getJson('/customers?per_page=15&page=1');
  getJson('/customers/search?q=Customer%201&per_page=15');
  getJson('/benchmark/json');

  if (__ENV.INCLUDE_CPU === '1' && Math.random() < 0.1) {
    getJson('/benchmark/cpu');
  }

  scenarioThink(0.3);
}
