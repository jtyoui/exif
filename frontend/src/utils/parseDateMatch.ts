const CST_OFFSET = "+08:00";

function escapeRegex(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

interface CaptureSpec {
  regex: RegExp;
  fields: string[];
}

function formatToCaptureSpec(format: string): CaptureSpec | null {
  const fields: string[] = [];
  let pattern = "^";

  for (let i = 0; i < format.length; i += 1) {
    if (format[i] === "%" && i + 1 < format.length) {
      switch (format[i + 1]) {
        case "Y":
          pattern += "(\\d{4})";
          fields.push("Y");
          break;
        case "y":
          pattern += "(\\d{2})";
          fields.push("y");
          break;
        case "m":
          pattern += "(\\d{2})";
          fields.push("m");
          break;
        case "d":
          pattern += "(\\d{2})";
          fields.push("d");
          break;
        case "H":
          pattern += "(\\d{2})";
          fields.push("H");
          break;
        case "M":
          pattern += "(\\d{2})";
          fields.push("M");
          break;
        case "S":
          pattern += "(\\d{2})";
          fields.push("S");
          break;
        default:
          pattern += escapeRegex(format.slice(i, i + 2));
      }
      i += 1;
      continue;
    }

    if (format[i] === " ") {
      pattern += "[ _]";
    } else {
      pattern += escapeRegex(format[i]);
    }
  }

  pattern += "$";
  return { regex: new RegExp(pattern), fields };
}

function layoutsForFormat(format: string): string[] {
  const layouts = [format];
  const spaceIndex = format.indexOf(" ");
  if (spaceIndex >= 0) {
    layouts.push(`${format.slice(0, spaceIndex)}_${format.slice(spaceIndex + 1)}`);
  }
  return layouts;
}

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

function buildCSTDate(parts: Record<string, number>): Date | null {
  let year = parts.Y ?? 0;
  if (parts.y !== undefined) {
    year = parts.y >= 70 ? 1900 + parts.y : 2000 + parts.y;
  }

  const month = parts.m ?? 1;
  const day = parts.d ?? 1;
  const hour = parts.H ?? 0;
  const minute = parts.M ?? 0;
  const second = parts.S ?? 0;

  const iso = `${year}-${pad2(month)}-${pad2(day)}T${pad2(hour)}:${pad2(minute)}:${pad2(second)}${CST_OFFSET}`;
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? null : date;
}

function parseWithLayout(format: string, value: string): Date | null {
  const spec = formatToCaptureSpec(format);
  if (!spec) return null;

  const match = value.match(spec.regex);
  if (!match) return null;

  const parts: Record<string, number> = {};
  for (let i = 0; i < spec.fields.length; i += 1) {
    parts[spec.fields[i]] = Number.parseInt(match[i + 1], 10);
  }

  return buildCSTDate(parts);
}

export function parseDateMatch(format: string, value: string): Date | null {
  const trimmed = value.trim();
  if (!trimmed) return null;

  switch (format) {
    case "unix_s": {
      const seconds = Number.parseInt(trimmed, 10);
      return Number.isNaN(seconds) ? null : new Date(seconds * 1000);
    }
    case "unix_ms": {
      const millis = Number.parseInt(trimmed, 10);
      return Number.isNaN(millis) ? null : new Date(millis);
    }
    default: {
      for (const layout of layoutsForFormat(format)) {
        const parsed = parseWithLayout(layout, trimmed);
        if (parsed) return parsed;
      }
      return null;
    }
  }
}

export function formatCST(date: Date): string {
  const parts = new Intl.DateTimeFormat("zh-CN", {
    timeZone: "Asia/Shanghai",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  }).formatToParts(date);

  const lookup = Object.fromEntries(parts.map((part) => [part.type, part.value]));
  return `${lookup.year}-${lookup.month}-${lookup.day} ${lookup.hour}:${lookup.minute}:${lookup.second}`;
}

export function formatMatchedTime(format: string, match: string, parsedTime?: string): string {
  if (parsedTime) return parsedTime;

  const parsed = parseDateMatch(format, match);
  return parsed ? formatCST(parsed) : match;
}
