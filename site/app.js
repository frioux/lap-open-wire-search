import sqlite3InitModule from './sqlite-wasm/index.mjs';
import { SEARCH_SQL, parseTime, scrubMatch, splitHighlights, timeSince } from './search.mjs';

const TITLE = 'Lost Art Press Open Wire Search';

const form = document.querySelector('form');
const heading = document.querySelector('h2');
const description = document.querySelector('meta[name="description"]');
const status = document.querySelector('#status');
const results = document.querySelector('#results');
const lastComment = document.querySelector('#last-comment');

let db;

function setStatus(message, isError = false) {
	status.textContent = message;
	status.classList.toggle('error', isError);
}

async function fetchDatabase() {
	// no-cache revalidates with the server every time (a cheap 304 when nothing
	// changed), so a new daily database is never hidden by a stale cached copy.
	const response = await fetch('db.db.gz', { cache: 'no-cache' });
	if (!response.ok) {
		throw new Error(`fetching the database failed: HTTP ${response.status}`);
	}
	const bytes = new Uint8Array(await response.arrayBuffer());
	// Some servers label .gz files with Content-Encoding: gzip, in which case
	// the browser has already decompressed the body.
	if (bytes[0] !== 0x1f || bytes[1] !== 0x8b) {
		return bytes;
	}
	const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'));
	return new Uint8Array(await new Response(stream).arrayBuffer());
}

async function openDatabase() {
	const [sqlite3, bytes] = await Promise.all([sqlite3InitModule(), fetchDatabase()]);
	const pointer = sqlite3.wasm.allocFromTypedArray(bytes);
	const memory = new sqlite3.oo1.DB();
	const rc = sqlite3.capi.sqlite3_deserialize(
		memory.pointer, 'main', pointer, bytes.length, bytes.length,
		sqlite3.capi.SQLITE_DESERIALIZE_FREEONCLOSE,
	);
	memory.checkRc(rc);
	return memory;
}

function renderLastComment() {
	const raw = db.selectValue('SELECT MAX(time) FROM fts_comments');
	if (!raw) {
		lastComment.textContent = 'unknown';
		return;
	}
	const parsed = parseTime(raw);
	if (!parsed) {
		lastComment.textContent = raw;
		return;
	}
	const time = document.createElement('time');
	time.dateTime = raw;
	time.textContent = parsed.label;
	lastComment.replaceChildren(time, ` (${timeSince(Date.now() - parsed.instant)} ago)`);
}

function renderMatch({ url, content }) {
	const item = document.createElement('li');
	const link = document.createElement('a');
	link.href = url;
	link.textContent = 'Source';
	item.append('[', link, '] - ');
	for (const { text, bold } of splitHighlights(content)) {
		if (bold) {
			const b = document.createElement('b');
			b.textContent = text;
			item.append(b);
		} else {
			item.append(text);
		}
	}
	return item;
}

function search(term, advanced) {
	const query = advanced ? term : scrubMatch(term);
	return query === '' ? [] : db.selectObjects(SEARCH_SQL, [query]);
}

// render makes the page reflect the current URL.
function render() {
	const params = new URLSearchParams(location.search);
	const term = params.get('q') ?? '';
	const advanced = params.get('advanced') === 'on';

	form.elements.q.value = term;
	form.elements.advanced.checked = advanced;

	const title = term === '' ? TITLE : `${TITLE}: ${term}`;
	document.title = title;
	heading.textContent = title;
	description.content = title;
	results.replaceChildren();

	// Until the database is ready the status shows loading (or why it failed).
	if (!db) {
		return;
	}
	setStatus('');
	if (term === '') {
		return;
	}
	try {
		const fragment = document.createDocumentFragment();
		for (const match of search(term, advanced)) {
			fragment.append(renderMatch(match));
		}
		results.append(fragment);
	} catch (error) {
		console.error('search error', error);
		setStatus('Search error. Please try a different query.', true);
	}
}

form.addEventListener('submit', (event) => {
	event.preventDefault();
	const params = new URLSearchParams(new FormData(form));
	history.pushState(null, '', `?${params}`);
	render();
});
window.addEventListener('popstate', render);

setStatus('Loading database…');
render();
try {
	db = await openDatabase();
	renderLastComment();
	render();
} catch (error) {
	console.error(error);
	setStatus(`Could not load the database, so search is unavailable. Try reloading the page. (${error.message})`, true);
}
