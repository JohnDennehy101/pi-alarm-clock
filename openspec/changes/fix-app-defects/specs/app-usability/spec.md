# Spec Delta

## MODIFIED Requirements

### Requirement: Human-readable errors with recovery

Whenever a server or client error surfaces, the app SHALL show a
human-readable sentence describing what failed, SHALL NOT show raw
exception text or stack details to the user, and SHALL offer a retry
action wherever the failed operation can be retried. When the server's
response explains the failure, the app SHALL show that explanation in
preference to a generic message. A shown error SHALL be dismissible or
clear on the next successful action.

#### Scenario: A status load fails

- **WHEN** a screen's load call fails
- **THEN** the screen shows a plain-language message with a Retry
  action instead of the exception's text

#### Scenario: An edit fails

- **WHEN** an edit action fails and the user retries it successfully
- **THEN** the error disappears and the acknowledged state is shown

#### Scenario: The server explains the error

- **WHEN** an action fails and the server's response carries an error
  message (for example a missing device or an unavailable speaker)
- **THEN** the app shows that message instead of a generic
  server-error sentence
