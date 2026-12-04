from dataclasses import dataclass
from datetime import date, datetime


@dataclass(frozen=True)
class Appointment:
    reference: str
    starts_at: datetime


def appointments_on(appointments: list[Appointment], day: date) -> list[Appointment]:
    return sorted(
        (appointment for appointment in appointments if appointment.starts_at.date() == day),
        key=lambda appointment: appointment.starts_at,
    )
