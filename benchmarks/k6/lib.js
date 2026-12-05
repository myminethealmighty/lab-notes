import http from 'k6/http';
import { check, sleep } from 'k6';

export function baseUrl() {
  const url = __ENV.BASE_URL || 'http://127.0.0.1:8001';
  return url.replace(/\/$/, '');
}

export function runtimeTag() {
  return __ENV.RUNTIME || 'unknown';
}

export function getJson(path) {
  const res = http.get(`${baseUrl()}${path}`, {
    headers: { Accept: 'application/json' },
    tags: { runtime: runtimeTag(), path },
  });
  check(res, {
    'status is 2xx': (r) => r.status >= 200 && r.status < 300,
  });
  return res;
}

export function scenarioThink(seconds) {
  sleep(seconds);
}
