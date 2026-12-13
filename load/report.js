import http from 'k6/http';
import encoding from 'k6/encoding';
import crypto from 'k6/crypto';
import { check, sleep } from 'k6';

const base = __ENV.BASE_URL || 'http://127.0.0.1:8080';
const password = __ENV.ADMIN_PASSWORD;
const status = __ENV.STATUS || 'planned';
if (!password || !['planned','completed','cancelled'].includes(status)) {
  throw new Error('Проверьте ADMIN_PASSWORD и STATUS');
}
const url = base + '/api/reports/flights?status=' + encodeURIComponent(status);
const headers = { Authorization: 'Basic ' + encoding.b64encode('admin:' + password) };
const header = 'id,flightNumber,departureAirport,arrivalAirport,departureTime,arrivalTime,aircraftType,status';

export const options = {
  vus: Number(__ENV.VUS || 1),
  duration: __ENV.DURATION || '20s',
  thresholds: { checks: ['rate==1'], http_req_failed: ['rate==0'] },
};

export default function () {
  const res = http.get(url, {headers, redirects: 0});
  const body = res.body || '';
  const lines = body.split('\r\n');
  const data = lines.slice(1, -1);
  check(res, {
    'HTTP 200': r => r.status === 200,
    'CSV attachment': r => (r.headers['Content-Type'] || '').startsWith('text/csv')
      && (r.headers['Content-Disposition'] || '').includes('flights.csv'),
    'header and CRLF': () => lines[0] === header && body.endsWith('\r\n'),
    'nonempty filtered rows': () => data.length > 0
      && data.every(row => row.endsWith(',"' + status + '"')),
    'same file as SQL check': () => !__ENV.EXPECTED_SHA256
      || crypto.sha256(body, 'hex') === __ENV.EXPECTED_SHA256,
  });
  sleep(1);
}
