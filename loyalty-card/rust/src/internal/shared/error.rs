use std::fmt;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DomainError {
    InvalidEmail,
    NotEnoughStamps
}

impl DomainError {
    pub fn code(&self) -> &'static str {
        match self {
            DomainError::InvalidEmail => "INVALID_EMAIL",
            DomainError::NotEnoughStamps => "NOT_ENOUGH_STAMPS",
        }
    }
}

impl fmt::Display for DomainError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            DomainError::InvalidEmail => write!(f, "invalid email"),
            DomainError::NotEnoughStamps => write!(f, "not enough stamps to redeem"),
        }
    }
}

impl std::error::Error for DomainError {}