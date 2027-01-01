import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { HL_END, HL_START, SEARCH_SQL, parseTime, scrubMatch, splitHighlights, timeSince } from './search.mjs';

test('scrubMatch', () => {
	// Cases from internal/lapdb/scrubmatch_test.go.
	assert.equal(scrubMatch('No. 3'), 'no 3');
	assert.equal(scrubMatch("Bench Plane'"), 'bench plane');
	assert.equal(scrubMatch('foo AND'), 'foo and');
	assert.equal(scrubMatch(' "*( '), '');
});

test('splitHighlights', () => {
	assert.deepEqual(splitHighlights(`a ${HL_START}chair${HL_END} & a stool`), [
		{ text: 'a ', bold: false },
		{ text: 'chair', bold: true },
		{ text: ' & a stool', bold: false },
	]);
	// Markup is passed through as plain text for the caller to set as text.
	assert.deepEqual(splitHighlights(`${HL_START}<script>alert('xss')</script>${HL_END} &amp;`), [
		{ text: "<script>alert('xss')</script>", bold: true },
		{ text: ' &amp;', bold: false },
	]);
	assert.deepEqual(splitHighlights(''), []);
});

test('timeSince', () => {
	assert.equal(timeSince(59_999), '0s');
	assert.equal(timeSince(5 * 60_000 + 30_000), '5m0s');
	assert.equal(timeSince(26 * 3_600_000 + 3 * 60_000), '26h3m0s');
	assert.equal(timeSince(-90 * 60_000), '-1h30m0s');
});

test('parseTime', () => {
	assert.deepEqual(parseTime('2026-06-20T23:53:17-04:00'), {
		instant: Date.UTC(2026, 5, 21, 3, 53, 17),
		label: 'Sat, 20 Jun 2026 23:53:17 -0400',
	});
	assert.equal(parseTime('2024-01-01T00:00:00Z').label, 'Mon, 01 Jan 2024 00:00:00 UTC');
	assert.equal(parseTime('yesterday'), null);
	assert.equal(parseTime('2024-13-01T00:00:00Z'), null);
});

const wasmDir = new URL('../_site/sqlite-wasm/', import.meta.url);

test('search query works in the wasm build', { skip: !existsSync(fileURLToPath(wasmDir)) && 'run maint/build-site.sh first' }, async (t) => {
	// This is the browser build, which fetches its .wasm; node's fetch can't
	// read file: URLs.
	const realFetch = globalThis.fetch;
	t.mock.method(globalThis, 'fetch', async (url, options) => {
		if (!String(url).startsWith('file:')) {
			return realFetch(url, options);
		}
		return new Response(await readFile(new URL(url)), { headers: { 'Content-Type': 'application/wasm' } });
	});
	const { default: sqlite3InitModule } = await import(new URL('index.mjs', wasmDir));
	const sqlite3 = await sqlite3InitModule();
	const db = new sqlite3.oo1.DB(':memory:');
	t.after(() => db.close());

	db.exec(await readFile(new URL('../maint/001-sqlite.sql', import.meta.url), 'utf8'));
	db.exec({
		sql: 'INSERT INTO fts_comments (author, time, url, inreplytourl, content) VALUES (?, ?, ?, ?, ?)',
		bind: ['Bob', '2024-01-01T00:00:00Z', 'http://example.com/1', '', 'I love hand planes'],
	});

	const matches = db.selectObjects(SEARCH_SQL, ['hand']);
	assert.equal(matches.length, 1);
	assert.equal(matches[0].author, 'Bob');
	assert.equal(matches[0].content, `I love ${HL_START}hand${HL_END} planes`);
	assert.throws(() => db.selectObjects(SEARCH_SQL, ['"unterminated']));
});
