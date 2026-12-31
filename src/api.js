import { Platform } from 'react-native';

// Where the server lives. Set EXPO_PUBLIC_API_URL in the app's .env file:
//   local, real phone on the same Wi-Fi:  http://YOUR-PC-IP:8080
//   deployed on Cloud Run:                https://campuspay-api-XXXX.europe-west1.run.app
// Defaults work for the Android emulator (10.0.2.2) and for web / iOS simulator (localhost).
const fallback = Platform.OS === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080';
export const API_URL = (process.env.EXPO_PUBLIC_API_URL || fallback).replace(/\/+$/, '');

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function request(path, options = {}) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 20000);
  try {
    const res = await fetch(`${API_URL}${path}`, { ...options, signal: controller.signal });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(body.error || `Server error (${res.status})`);
    return body;
  } catch (e) {
    if (e.name === 'AbortError') throw new Error('The server took too long to answer.');
    if (/Network request failed|Failed to fetch/i.test(e.message || '')) {
      throw new Error('Cannot reach the CampusPay server. Check your internet connection.');
    }
    throw e;
  } finally {
    clearTimeout(timer);
  }
}

// Asks the server to send the MTN MoMo prompt to the student's phone.
export function initiatePayment({ studentName, email, phoneNumber, feeIds, amountXAF }) {
  return request('/api/payments/initiate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ studentName, email, phoneNumber, feeIds, amountXAF }),
  });
}

export function getPaymentStatus(referenceId) {
  return request(`/api/payments/status/${encodeURIComponent(referenceId)}`);
}

// Polls every 3 seconds until SUCCESSFUL or FAILED. If the student has not answered after
// timeoutMs it returns the last (PENDING) status. A few failed polls in a row (weak network)
// are tolerated, because the payment may still be going through on MTN's side.
export async function waitForPayment(referenceId, { intervalMs = 3000, timeoutMs = 150000, shouldStop = () => false } = {}) {
  const started = Date.now();
  let last = { referenceId, status: 'PENDING' };
  let errors = 0;
  while (Date.now() - started < timeoutMs) {
    await sleep(intervalMs);
    if (shouldStop()) return last;
    try {
      last = await getPaymentStatus(referenceId);
      errors = 0;
      if (last.status === 'SUCCESSFUL' || last.status === 'FAILED') return last;
    } catch (e) {
      if (++errors >= 5) throw e;
    }
  }
  return last;
}
