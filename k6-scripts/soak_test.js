import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, HEADERS, generatePayload, THRESHOLDS } from './config.js';

export const options = {
  stages: [
    { duration: '1m', target: 20 },   // Ramp up
    { duration: '15m', target: 20 },  // Sustain load for a significant period
    { duration: '1m', target: 0 },    // Ramp down
  ],
  thresholds: THRESHOLDS.SOAK,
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
