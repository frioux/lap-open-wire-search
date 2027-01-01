// Pure helpers for the search page: no DOM or wasm dependency.

export const HL_START = '{{{HLSTART}}}';
export const HL_END = '{{{HLEND}}}';

export const SEARCH_SQL = `SELECT author, time, url, inreplytourl, highlight(fts_comments, 4, '${HL_START}', '${HL_END}') as content FROM fts_comments(?) ORDER BY rank`;

// scrubMatch reduces user input to words that are safe to use as an FTS5 query.
export function scrubMatch(s) {
	return s.toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim();
}

// splitHighlights turns content marked up by highlight() into segments of
// {text, bold}, so that it can be rendered without ever parsing it as HTML.
export function splitHighlights(content) {
	const segments = [];
	let bold = false;
	// The capturing group keeps the markers in the split result.
	for (const part of content.split(/(\{\{\{HL(?:START|END)\}\}\})/)) {
		if (part === HL_START) {
			bold = true;
		} else if (part === HL_END) {
			bold = false;
		} else if (part !== '') {
			segments.push({ text: part, bold });
		}
	}
	return segments;
}

// timeSince formats a duration in milliseconds, truncated to the minute, like
// "26h3m0s".
export function timeSince(ms) {
	const minutes = Math.trunc(ms / 60000);
	if (minutes === 0) {
		return '0s';
	}
	const abs = Math.abs(minutes);
	const hours = Math.floor(abs / 60);
	return `${minutes < 0 ? '-' : ''}${hours ? `${hours}h` : ''}${abs % 60}m0s`;
}

// parseTime reads an RFC 3339 timestamp, returning the instant and a readable
// date in the timestamp's own UTC offset, or null if it can't be parsed.
export function parseTime(raw) {
	const m = /^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.\d+)?(Z|[+-]\d\d:\d\d)$/.exec(raw);
	if (!m) {
		return null;
	}
	const instant = Date.parse(raw);
	const wallClock = Date.parse(`${m[1]}Z`);
	if (Number.isNaN(instant) || Number.isNaN(wallClock)) {
		return null;
	}
	const zone = m[2] === 'Z' ? 'UTC' : m[2].replace(':', '');
	return { instant, label: new Date(wallClock).toUTCString().replace('GMT', zone) };
}
