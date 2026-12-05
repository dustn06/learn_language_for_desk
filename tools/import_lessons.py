#!/usr/bin/env python3
"""Convert a lesson-authoring CSV into the JSON pack consumed by the Go app.

Usage: python3 tools/import_lessons.py input.csv output.json
CSV columns: id,language,title,description,level,durationMinutes,questions
The questions column is a JSON array, so commas and non-Latin text are safe.
"""

from __future__ import annotations

import csv
import json
import sys
from pathlib import Path
from typing import Any

REQUIRED = {"id", "language", "title", "questions"}
QUESTION_TYPES = {"vocab", "blank", "listen", "write"}


def fail(message: str) -> None:
    raise SystemExit(f"import error: {message}")


def read_lessons(source: Path) -> list[dict[str, Any]]:
    with source.open("r", encoding="utf-8-sig", newline="") as handle:
        reader = csv.DictReader(handle)
        columns = set(reader.fieldnames or [])
        missing = REQUIRED - columns
        if missing:
            fail(f"missing CSV columns: {', '.join(sorted(missing))}")

        lessons: list[dict[str, Any]] = []
        seen_ids: set[str] = set()
        for line, row in enumerate(reader, start=2):
            lesson_id = (row.get("id") or "").strip()
            if not lesson_id:
                fail(f"line {line}: lesson id is required")
            if lesson_id in seen_ids:
                fail(f"line {line}: duplicate lesson id {lesson_id!r}")
            seen_ids.add(lesson_id)
            try:
                questions = json.loads(row.get("questions") or "")
            except json.JSONDecodeError as exc:
                fail(f"line {line}: questions must be valid JSON ({exc})")
            if not isinstance(questions, list) or not questions:
                fail(f"line {line}: questions must be a non-empty JSON array")
            question_ids: set[str] = set()
            for question in questions:
                if not isinstance(question, dict):
                    fail(f"line {line}: every question must be a JSON object")
                question_id = question.get("id")
                if not isinstance(question_id, str) or not question_id or question_id in question_ids:
                    fail(f"line {line}: question IDs must be non-empty and unique")
                question_ids.add(question_id)
                kind = question.get("type")
                if kind not in QUESTION_TYPES:
                    fail(f"line {line}: unsupported question type {kind!r}")
                if kind == "write":
                    if not question.get("accepted"):
                        fail(f"line {line}: writing questions need an accepted answer")
                elif len(question.get("options", [])) != 4 or not 0 <= question.get("answer", -1) < 4:
                    fail(f"line {line}: multiple-choice questions need four options and answer 0..3")

            lesson: dict[str, Any] = {
                "id": lesson_id,
                "language": (row.get("language") or "").strip().lower(),
                "title": (row.get("title") or "").strip(),
                "description": (row.get("description") or "").strip(),
                "level": (row.get("level") or "A1").strip(),
                "questions": questions,
            }
            duration = (row.get("durationMinutes") or "").strip()
            if duration:
                try:
                    lesson["durationMinutes"] = int(duration)
                except ValueError:
                    fail(f"line {line}: durationMinutes must be an integer")
            lessons.append(lesson)
        if not lessons:
            fail("CSV has a header but no lesson rows")
        return lessons


def main(argv: list[str]) -> int:
    if len(argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    source, destination = map(Path, argv[1:])
    try:
        lessons = read_lessons(source)
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_text(json.dumps(lessons, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    except OSError as exc:
        fail(str(exc))
    print(f"Wrote {len(lessons)} lesson(s) to {destination}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
