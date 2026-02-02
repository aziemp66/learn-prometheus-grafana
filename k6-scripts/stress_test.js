import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, HEADERS, generatePayload, THRESHOLDS } from './config.js';

export const options = {
  stages: [
    { duration: '1m', target: 50 },  // Ramp up to 50 VUs (below breakage point)
    { duration: '2m', target: 50 },
    { duration: '1m', target: 100 }, // Ramp up to 100 VUs (approaching breakage)
    { duration: '2m', target: 100 },
    { duration: '1m', target: 0 },   // Ramp down
  ],
  thresholds: THRESHOLDS.STRESS,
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
