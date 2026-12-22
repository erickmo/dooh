// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { formatNumber, readNumber } from './NumberInput';

describe('number box text', () => {
  it('shows dots between thousands', () => {
    expect(formatNumber('150000', true)).toBe('150.000');
    expect(formatNumber('1500000', true)).toBe('1.500.000');
  });

  it('shows a decimal comma, and keeps 0 and empty apart', () => {
    expect(formatNumber('12.5', true)).toBe('12,5');
    expect(formatNumber('0', true)).toBe('0');
    expect(formatNumber('', true)).toBe('');
  });

  it('shows no dots when grouping is off', () => {
    expect(formatNumber('1920', false)).toBe('1920');
  });

  it('reads typed text back to plain digits', () => {
    expect(readNumber('1.500.000', 0)).toBe('1500000');
    expect(readNumber('12,5', 2)).toBe('12.5');
    expect(readNumber('12,', 2)).toBe('12.');
    expect(readNumber('12,599', 2)).toBe('12.59');
    expect(readNumber('12,5', 0)).toBe('12');
    expect(readNumber('', 0)).toBe('');
    expect(readNumber(',', 2)).toBe('');
  });
});
