import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, HEADERS, generatePayload, THRESHOLDS } from './config.js';

export const options = {
  vus: 1, // 1 Virtual User
  duration: '1m', // Short duration
  thresholds: THRESHOLDS.SMOKE,
};

export default function () {
  const payload = generatePayload();
  const params = { headers: HEADERS };

  const res = http.post(`${BASE_URL}/api/v1/process`, payload, params);

  check(res, {
    'status is 200': (r) => r.status === 200,
  });

  sleep(1);
}
