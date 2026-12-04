use crate::internal::shared::{error::DomainError, vo::email::Email};
pub struct LoyaltyCard {
    email: Email,
    stamps: u32,
    redeemed: u32,
}

pub struct CreatePayload <'a>{
    email: &'a str
}

pub struct RestorePayload <'a>{
    email: &'a str,
    stamps: u32,
    redeemed: u32,
}

const TOTAL_STAMPS_TO_REDEEM: u32 = 10;

impl LoyaltyCard {
    pub fn create(payload: CreatePayload) -> Result<LoyaltyCard, DomainError> {
        let email = Email::create(String::from(payload.email))?;

        Ok(Self {
            email,
            stamps: 0,
            redeemed: 0,
        })
    }

    pub fn restore(payload: RestorePayload) -> Result<LoyaltyCard, DomainError> {
        let email = Email::restore(String::from(payload.email))?;

        Ok(Self {
            email,
            stamps: payload.stamps,
            redeemed: payload.redeemed,
        })
    }

    pub fn add_stamps(&mut self) {
        self.stamps += 1;
    }

    pub fn redeem(&mut self) -> Result<(), DomainError> {
        if !self.can_redeem() {
            return Err(DomainError::NotEnoughStamps)
        }

        self.stamps -= TOTAL_STAMPS_TO_REDEEM;
        self.redeemed += 1;

        Ok(())
    }

    pub fn can_redeem(&self) -> bool {
        self.stamps >= TOTAL_STAMPS_TO_REDEEM
    }

    pub fn get_email(&self) -> &str{
        return &self.email.get_value()
    }

    pub fn get_stamps(&self) -> u32{
        return self.stamps
    } 

    pub fn get_redeemed(&self) -> u32{
        return self.redeemed
    } 
}

#[cfg(test)]
mod tests {
    use crate::internal::shared::vo::email;

use super::*;

    #[test]
    fn create_loyalty_card() {
        let card = LoyaltyCard::create(CreatePayload { email: "ana@cafe.com" }).expect("loyalty card should exist");

        assert_eq!(card.get_email(), "ana@cafe.com");
        assert_eq!(card.get_stamps(), 0);
        assert_eq!(card.get_redeemed(), 0);
        assert!(!card.can_redeem()); 
    }

    #[test]
    fn restore_loyalty_card() {
        let card = LoyaltyCard::restore(RestorePayload { email: "ana@cafe.com" , stamps: 20, redeemed: 20 }).expect("loyalty card should exist");

        assert_eq!(card.get_email(), "ana@cafe.com");
        assert_eq!(card.get_stamps(), 20);
        assert_eq!(card.get_redeemed(), 20);
    }

    #[test]
    fn add_stamps_to_loyalty_card() {
        let mut card = LoyaltyCard::create(CreatePayload { email: "ana@cafe.com" }).expect("loyalty card should exist");

        assert_eq!(card.get_stamps(), 0);
        card.add_stamps();
        assert_eq!(card.get_stamps(), 1);
        card.add_stamps();
        assert_eq!(card.get_stamps(), 2);
        card.add_stamps();
        assert_eq!(card.get_stamps(), 3);
    }

    #[test]
    fn redeem_stamps_from_loyalty_card() {
        let mut card = LoyaltyCard::create(CreatePayload { email: "ana@cafe.com" }).expect("loyalty card should exist");
        
        assert!(!card.can_redeem()); 

        for _ in 1..=12 {
            card.add_stamps();
        } 

        assert_eq!(card.get_stamps(), 12);
        assert!(card.can_redeem());

        card.redeem().expect("should redeem");

        assert_eq!(card.get_stamps(), 2);
        assert_eq!(card.get_redeemed(), 1);
        assert!(!card.can_redeem()); 


        card.add_stamps();

        assert_eq!(card.get_stamps(), 3);
        assert_eq!(card.get_redeemed(), 1);
        assert!(!card.can_redeem()); 

    }

    #[test]
    fn error_when_redeem_without_enough_stamsp() {
        let mut card = LoyaltyCard::create(CreatePayload { email: "ana@cafe.com" }).expect("loyalty card should exist");

        let err = card.redeem().unwrap_err();

        assert_eq!(err, DomainError::NotEnoughStamps)
    } 
}