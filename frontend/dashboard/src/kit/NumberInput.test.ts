// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { formatNumber, isUnclear, readNumber } from './NumberInput';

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
    expect(readNumber('', 0)).toBe('');
    expect(readNumber(',', 2)).toBe('');
  });

  it('reads every digit in a whole-number box, whatever the thousand mark', () => {
    expect(readNumber('1,500,000', 0)).toBe('1500000');
    expect(readNumber('Rp 1.500.000', 0)).toBe('1500000');
    expect(readNumber('1.50', 0)).toBe('150'); // a digit deleted from 1.500
  });

  it('cuts pasted cents off a whole-number box', () => {
    expect(readNumber('1.500.000,00', 0)).toBe('1500000');
    expect(readNumber('1,500,000.00', 0)).toBe('1500000');
  });

  it('knows a price it must not guess', () => {
    for (const s of ['65.50', '65.5', '1.500.50', '1.5,00', '65,000', '1,500.50', '1,500,000']) expect(isUnclear(s, 2), s).toBe(true);
    for (const s of ['', '65', '65.', '65.000', '1.500.', '65,', '65,50', '1.500.000,5', 'Rp 65.000']) expect(isUnclear(s, 2), s).toBe(false);
  });
});
