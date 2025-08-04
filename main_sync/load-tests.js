import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 50,
  duration: '10s',
};

export default function () {
  const payload = JSON.stringify({ user_id: 1, action: 'create' });

  const res = http.post('http://localhost:8081/task', payload, {
    headers: { 'Content-Type': 'application/json' },
  });

  check(res, {
    'status é 200': (r) => r.status === 200,
  });

  sleep(0.1);
}
