use serde::Deserialize;
use std::{collections::HashSet, env, fs, process};

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
struct Lesson {
    id: String,
    language: String,
    title: String,
    questions: Vec<Question>,
}

#[derive(Debug, Deserialize)]
struct Question {
    id: String,
    #[serde(rename = "type")]
    kind: String,
    #[serde(default)]
    options: Vec<String>,
    #[serde(default)]
    answer: Option<usize>,
    #[serde(default)]
    accepted: Vec<String>,
}

fn validate(lessons: &[Lesson]) -> Result<(), String> {
    if lessons.is_empty() {
        return Err("lesson pack is empty".into());
    }
    let mut ids = HashSet::new();
    for lesson in lessons {
        if lesson.id.trim().is_empty() || lesson.title.trim().is_empty() {
            return Err("every lesson needs a non-empty id and title".into());
        }
        if !ids.insert(&lesson.id) {
            return Err(format!("duplicate lesson id {:?}", lesson.id));
        }
        if lesson.language.trim().is_empty() || lesson.questions.is_empty() {
            return Err(format!("lesson {:?} needs a language and at least one question", lesson.id));
        }
        let mut question_ids = HashSet::new();
        for question in &lesson.questions {
            if question.id.trim().is_empty() || !question_ids.insert(&question.id) {
                return Err(format!("lesson {:?}: question IDs must be unique and non-empty", lesson.id));
            }
            match question.kind.as_str() {
                "write" if question.accepted.is_empty() => {
                    return Err(format!("question {:?}: writing question needs accepted answers", question.id));
                }
                "vocab" | "blank" | "listen" => {
                    let Some(answer) = question.answer else {
                        return Err(format!("question {:?}: missing answer index", question.id));
                    };
                    if question.options.len() != 4 || answer >= question.options.len() {
                        return Err(format!("question {:?}: expected four options and answer 0..3", question.id));
                    }
                }
                "write" => {}
                unknown => return Err(format!("question {:?}: unknown type {unknown:?}", question.id)),
            }
        }
    }
    Ok(())
}

fn main() {
    let path = env::args().nth(1).unwrap_or_else(|| {
        eprintln!("usage: lessoncheck <lesson-pack.json>");
        process::exit(2);
    });
    let contents = fs::read_to_string(&path).unwrap_or_else(|error| {
        eprintln!("cannot read {path}: {error}");
        process::exit(2);
    });
    let lessons: Vec<Lesson> = serde_json::from_str(&contents).unwrap_or_else(|error| {
        eprintln!("invalid lesson JSON: {error}");
        process::exit(1);
    });
    if let Err(error) = validate(&lessons) {
        eprintln!("lesson validation failed: {error}");
        process::exit(1);
    }
    println!("{} lesson(s) validated successfully", lessons.len());
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn accepts_valid_multiple_choice_lesson() {
        let lesson = Lesson {
            id: "greetings".into(), language: "en".into(), title: "Greetings".into(),
            questions: vec![Question { id: "hello".into(), kind: "vocab".into(), options: vec!["Hi".into(), "Bye".into(), "Thanks".into(), "Please".into()], answer: Some(0), accepted: vec![] }],
        };
        assert!(validate(&[lesson]).is_ok());
    }

    #[test]
    fn rejects_wrong_option_count() {
        let lesson = Lesson {
            id: "greetings".into(), language: "en".into(), title: "Greetings".into(),
            questions: vec![Question { id: "hello".into(), kind: "vocab".into(), options: vec!["Hi".into()], answer: Some(0), accepted: vec![] }],
        };
        assert!(validate(&[lesson]).is_err());
    }
}
