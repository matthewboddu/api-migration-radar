# API Migration Radar

Find every team that still calls your old API, warn them, and switch it off safely on a schedule.

## The real problem

In a company with many internal services, APIs change all the time. Old endpoints have to be retired.

Today this usually goes like this:

1. The platform team posts one notice to everyone: "v1 goes away on 1 March."
2. Busy teams miss it or put it off.
3. On 1 March the endpoint is switched off, and some team's app breaks.

The hard part is not sending the notice. The hard part is knowing **which teams still call the old endpoint**.
Without that, the platform team either breaks people or keeps old code alive forever.

## Why this is a known, unsolved pain

- The IETF made two official HTTP headers just for this: `Sunset` ([RFC 8594](https://www.rfc-editor.org/rfc/rfc8594)) and `Deprecation` ([RFC 9745](https://www.rfc-editor.org/rfc/rfc9745)). They tell a client "this is going away", but only if someone reads them.
- One report describes an old API version still carrying 40% of its traffic six months after its sunset date ([source](https://dev.to/geekyants/the-deprecation-notice-nobody-reads-1i96)).
- Another calls retiring an API "a consumer-census problem": the usual tools assume you already know who your consumers are ([source](https://dev.to/danielwe/you-deprecated-the-internal-library-the-repos-still-using-it-never-saw-the-warning-2bme)).

Big API gateways show raw traffic charts, and changelogs and emails go to everyone.
No simple open tool joins the three things a platform team needs:
**who still calls it**, **have they been told**, and **switch it off on a schedule**.

## What API Migration Radar does

- **Onboarding:** a service team registers its API with a short wizard and uploads its OpenAPI file.
- **Watching:** a small Go proxy sits in front of the API and records which consumer team makes each call.
- **Finding changes:** when v2 arrives, it compares the two OpenAPI files and lists the endpoints that were removed.
- **Warning the right teams:** it sends a notice only to the teams that still call a retiring endpoint.
- **Retiring on a timeline:** announced, then warning headers, then short brownouts, then fully off (HTTP 410).
- **Dashboard:** shows, for each old endpoint, which teams have moved and which still call it.

Built with Go and Angular.

> Work in progress.
