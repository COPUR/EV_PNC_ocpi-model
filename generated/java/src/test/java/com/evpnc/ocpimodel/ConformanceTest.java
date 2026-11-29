package com.evpnc.ocpimodel;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertInstanceOf;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.fasterxml.jackson.databind.JsonNode;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Comparator;
import java.util.List;
import java.util.Set;
import java.util.stream.Stream;
import org.junit.jupiter.api.Test;

/** Same fixtures and spec examples as generated/python/tests, parsed by the Java 26 types. */
class ConformanceTest {
    private static final Path REPO = Path.of(System.getProperty("repo.root"));

    private static <T> void roundTrip(Path file, Class<T> type) throws IOException {
        String raw = Files.readString(file);
        JsonNode original = OcpiJson.mapper().readTree(raw);
        T parsed = OcpiJson.decode(raw, type);
        JsonNode encoded = OcpiJson.mapper().readTree(OcpiJson.encode(parsed));
        assertEquals(original, encoded, file.getFileName().toString());
    }

    @Test
    void eventFixturesRoundTrip() throws IOException {
        roundTrip(REPO.resolve("examples/events/token-authorize-requested.json"), TokenAuthorizeRequested.class);
        roundTrip(REPO.resolve("examples/events/token-authorize-decided.json"), TokenAuthorizeDecided.class);
        roundTrip(REPO.resolve("examples/events/session-started.json"), SessionStarted.class);
        roundTrip(REPO.resolve("examples/events/session-updated.json"), SessionUpdated.class);
        roundTrip(REPO.resolve("examples/events/session-ended.json"), SessionEnded.class);
        roundTrip(REPO.resolve("examples/events/cdr-received.json"), CdrReceived.class);
        roundTrip(REPO.resolve("examples/events/grant-changed.json"), GrantChanged.class);
    }

    @Test
    void eventFixturesParsePolymorphically() throws IOException {
        DomainEvent requested = OcpiJson.parseEvent(
            Files.readString(REPO.resolve("examples/events/token-authorize-requested.json"))
        );
        assertInstanceOf(TokenAuthorizeRequested.class, requested);

        DomainEvent grant = OcpiJson.parseEvent(
            Files.readString(REPO.resolve("examples/events/grant-changed.json"))
        );
        assertInstanceOf(GrantChanged.class, grant);

        assertThrows(IllegalArgumentException.class, () ->
            OcpiJson.parseEvent("{\"event_type\":\"Nope\"}")
        );
    }

    @Test
    void ocpiFixturesRoundTrip() throws IOException {
        roundTrip(REPO.resolve("examples/ocpi/session.json"), Session.class);
        roundTrip(REPO.resolve("examples/ocpi/cdr-with-extension.json"), CDR.class);
    }

    @Test
    void eventTypeDefaultIsWritten() {
        GrantChanged ev = OcpiJson.decode(
            """
            {"event_id":"e","schema_version":"0.1.0","occurred_at":"2026-11-02T09:15:00Z","producer":"p",
             "grant_id":"g","subject_ref":"s","purpose":"x","change":"GRANTED","effective_at":"2026-11-02T10:00:00Z"}
            """,
            GrantChanged.class
        );
        assertEquals("GrantChanged", ev.eventType());
        assertTrue(OcpiJson.encode(ev).contains("\"event_type\":\"GrantChanged\""));
    }

    @Test
    void specExamplesParse() throws IOException {
        String specEnv = System.getenv("OCPI_SPEC_DIR");
        if (specEnv == null || specEnv.isBlank()) {
            return;
        }
        Set<String> knownBad = Set.of(
            "cdr_example.json",
            "tariff_put_example.json",
            "location_example.json",
            "location_example_parking_garage_opening_hours.json"
        );
        Path dir = Path.of(specEnv, "examples");
        int parsed = 0;
        parsed += parsePrefix(dir, "session_example", Session.class, knownBad);
        parsed += parsePrefix(dir, "tariff_", Tariff.class, knownBad);
        parsed += parsePrefix(dir, "token_example", Token.class, knownBad);
        parsed += parsePrefix(dir, "token_put", Token.class, knownBad);
        parsed += parsePrefix(dir, "location_example", Location.class, knownBad);
        parsed += parsePrefix(dir, "credentials_example", Credentials.class, knownBad);
        assertTrue(parsed >= 30, "expected at least 30 spec examples, parsed " + parsed);
    }

    private static <T> int parsePrefix(Path dir, String prefix, Class<T> type, Set<String> knownBad)
            throws IOException {
        List<Path> files;
        try (Stream<Path> s = Files.list(dir)) {
            files = s.filter(p -> {
                    String name = p.getFileName().toString();
                    return name.startsWith(prefix) && name.endsWith(".json") && !knownBad.contains(name);
                })
                .sorted(Comparator.comparing(p -> p.getFileName().toString()))
                .toList();
        }
        for (Path f : files) {
            OcpiJson.decode(Files.readString(f), type);
        }
        return files.size();
    }
}
