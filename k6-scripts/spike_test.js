import http from 'k6/http';
import { check, sleep } from 'k6';
import { BASE_URL, HEADERS, generatePayload, THRESHOLDS } from './config.js';

export const options = {
  stages: [
    { duration: '30s', target: 5 },    // Low load
    { duration: '10s', target: 100 },  // Huge spike!
    { duration: '1m', target: 100 },   // Sustain spike
    { duration: '10s', target: 5 },    // Scale down
    { duration: '30s', target: 5 },    // Recovery period
    { duration: '10s', target: 0 },
  ],
  thresholds: THRESHOLDS.SPIKE,
};

export default function () {
  const payload = generatePayload();
  const params = { headers: HEADERS };

  // Test payment processing
  const processRes = http.post(`${BASE_URL}/api/v1/process`, payload, params);

  check(processRes, {
    'process: status is 200': (r) => r.status === 200,
    'process: has transaction_id': (r) => r.json('transaction_id') !== undefined,
  });

  // Test payment status if processing was successful
  if (processRes.status === 200 && processRes.json('transaction_id')) {
    const transactionId = processRes.json('transaction_id');
    const statusRes = http.get(`${BASE_URL}/api/v1/status/${transactionId}`, params);

    check(statusRes, {
      'status: status is 200': (r) => r.status === 200,
      'status: has status field': (r) => r.json('status') !== undefined,
    });
  }

  sleep(1);
}

