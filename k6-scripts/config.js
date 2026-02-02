export const BASE_URL = __ENV.BASE_URL || 'http://payment-service:8080';

export const HEADERS = {
  'Content-Type': 'application/json',
};

export function generatePayload() {
  return JSON.stringify({
    amount: Math.floor(Math.random() * 1000) + 1,
    currency: "USD",
    from_account: `user_${Math.floor(Math.random() * 1000)}`,
    to_account: `merchant_${Math.floor(Math.random() * 100)}`
  });
}

export const THRESHOLDS = {
    SMOKE: {
        'http_req_duration': ['p(99)<500'], // 99% of requests must complete below 500ms
    },
    LOAD: {
        'http_req_duration': ['p(95)<500'],
        'http_req_failed': ['rate<0.01'], // http errors should be less than 1%
    },
    STRESS: {
        'http_req_duration': ['p(95)<1000'],
        'http_req_failed': ['rate<0.05'],
    },
    SPIKE: {
        'http_req_failed': ['rate<0.05'],
    },
    SOAK: {
        'http_req_duration': ['p(95)<500'],
        'http_req_failed': ['rate<0.01'],
    }
};
