import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

export let errorRate = new Rate('errors');

export let options = {
  vus: 1,
  duration: '10s',
  thresholds: {
    errors: ['rate<0.01'],
  },
};

export default function () {
  const url = 'http://127.0.0.1:8080/hello';
  const payload = JSON.stringify({ name: `Irsal-${__VU}-${__ITER}` });
  const params = { headers: { 'Content-Type': 'application/json' } };

  const res = http.post(url, payload, params);

  const ok = check(res, {
    'status is 200': (r) => r.status === 200,
    'body has message': (r) => {
      try {
        const obj = JSON.parse(r.body);
        return obj.message && obj.message.includes('Halo');
      } catch (e) {
        return false;
      }
    },
  });

  if (!ok) errorRate.add(1);

  // pacing singkat
  sleep(0.01);
}
