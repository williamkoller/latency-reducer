import http from 'k6/http';
import { check } from 'k6';

export let options = {
  vus: 50,
  duration: '10s',
};

export default function () {
  let res = http.post(
    'http://localhost:8080/task',
    JSON.stringify({ user_id: 1, action: 'create' }),
    { headers: { 'Content-Type': 'application/json' } }
  );

  check(res, { 'status is 202': (r) => r.status === 202 });
}
