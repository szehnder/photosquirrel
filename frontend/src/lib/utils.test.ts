import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import {
  formatFileSize,
  formatDate,
  truncate,
  formatConfidence,
  debounce,
} from './utils';

describe('formatFileSize', () => {
  it('formats 0 bytes correctly', () => {
    expect(formatFileSize(0)).toBe('0 B');
  });

  it('formats bytes correctly', () => {
    expect(formatFileSize(500)).toBe('500 B');
  });

  it('formats kilobytes correctly', () => {
    expect(formatFileSize(1024)).toBe('1.0 KB');
    expect(formatFileSize(1536)).toBe('1.5 KB');
  });

  it('formats megabytes correctly', () => {
    expect(formatFileSize(1048576)).toBe('1.0 MB');
    expect(formatFileSize(1572864)).toBe('1.5 MB');
  });

  it('formats gigabytes correctly', () => {
    expect(formatFileSize(1073741824)).toBe('1.0 GB');
  });
});

describe('formatDate', () => {
  it('formats Unix timestamp correctly', () => {
    const timestamp = 1609545600; // 2021-01-02 00:00:00 UTC (avoid timezone edge cases)
    const result = formatDate(timestamp);
    // Result should contain date components (timezone-agnostic check)
    expect(result).toBeTruthy();
    expect(result.length).toBeGreaterThan(0);
    expect(result).toMatch(/\d{1,2}:\d{2}/); // Should contain time
  });

  it('formats Date object correctly', () => {
    const date = new Date(2021, 5, 15, 12, 30); // June 15, 2021, 12:30 (local time)
    const result = formatDate(date);
    expect(result).toBeTruthy();
    expect(result).toContain('2021');
    expect(result).toMatch(/Jun/); // Month abbreviation
  });
});

describe('truncate', () => {
  it('returns original text if shorter than max length', () => {
    expect(truncate('Hello', 10)).toBe('Hello');
  });

  it('truncates text longer than max length', () => {
    expect(truncate('Hello World!', 8)).toBe('Hello...');
  });

  it('returns text as-is if exactly max length', () => {
    expect(truncate('Hello', 5)).toBe('Hello');
  });

  it('handles empty string', () => {
    expect(truncate('', 10)).toBe('');
  });
});

describe('formatConfidence', () => {
  it('formats 0 confidence', () => {
    expect(formatConfidence(0)).toBe('0%');
  });

  it('formats 100% confidence', () => {
    expect(formatConfidence(1)).toBe('100%');
  });

  it('formats partial confidence', () => {
    expect(formatConfidence(0.75)).toBe('75%');
  });

  it('rounds correctly', () => {
    expect(formatConfidence(0.756)).toBe('76%');
  });
});

describe('debounce', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('debounces function calls', () => {
    const func = vi.fn();
    const debouncedFunc = debounce(func, 100);

    debouncedFunc();
    debouncedFunc();
    debouncedFunc();

    expect(func).not.toHaveBeenCalled();

    vi.advanceTimersByTime(100);

    expect(func).toHaveBeenCalledTimes(1);
  });

  it('calls function with correct arguments', () => {
    const func = vi.fn();
    const debouncedFunc = debounce(func, 100);

    debouncedFunc('test', 123);

    vi.advanceTimersByTime(100);

    expect(func).toHaveBeenCalledWith('test', 123);
  });

  it('resets timer on subsequent calls', () => {
    const func = vi.fn();
    const debouncedFunc = debounce(func, 100);

    debouncedFunc();
    vi.advanceTimersByTime(50);
    debouncedFunc();
    vi.advanceTimersByTime(50);

    expect(func).not.toHaveBeenCalled();

    vi.advanceTimersByTime(50);

    expect(func).toHaveBeenCalledTimes(1);
  });
});
