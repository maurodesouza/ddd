use regex::Regex;
use std::sync::LazyLock;

use crate::internal::shared::error::DomainError;

static EMAIL_REGEX: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"^[^@\s]+@[^@\s.]+(\.[^@\s.]+)+$").unwrap());


#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Email {
    value: String
}

impl Email {
    pub fn create(value: String) -> Result<Self, DomainError> {
        let normalized = Email::normalize(&value);
        Email::validate(&normalized)?;
        Ok(Self{ value: normalized })
    }

    pub fn restore(value: String) -> Result<Self, DomainError>  {
        let normalized = Email::normalize(&value);
        Email::validate(&normalized)?;
        Ok(Self{ value: normalized })
    }

    fn normalize(email: &str) -> String {
        email.trim().to_lowercase()
    }

    fn validate(email: &str ) -> Result<(), DomainError> {
        if EMAIL_REGEX.is_match(email) { Ok(()) } else { Err(DomainError::InvalidEmail) }
    }


    pub fn get_value(&self) -> &str {
        return &self.value
    }

    fn equals(&self, other: &Email) -> bool {
        self.value == other.value
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn normalizes_the_value() {
        let email = Email::create(String::from("  Ana@Cafe.COM ")).expect("email should be valid");

        assert_eq!(email.get_value(), "ana@cafe.com");
    }

    #[test]
    fn rejects_invalid_values() {
        let invalids = [
			"",
			"   ",
			"ana",
			"@cafe.com",
			"ana@@cafe.com",
			"ana b@cafe.com",
			"ana@cafe",
			"ana@.com",
			"ana@cafe.",
			"ana@.cafe.com",
			"ana@cafe.com.",
			"ana@cafe..com",
        ];

        for value in invalids {
            assert_eq!(Email::create(String::from(value)), Err(DomainError::InvalidEmail), "value {:?}", value);
        }
    }

    #[test]
    fn compares_by_value() {
        let upper = Email::create(String::from("ANA@cafe.com")).expect("email should be valid");
        let lower = Email::create(String::from("ana@cafe.com")).expect("email should be valid");
        let other = Email::create(String::from("bia@cafe.com")).expect("email should be valid");

        assert!(upper.equals(&lower));
        assert!(!upper.equals(&other));
    }
}