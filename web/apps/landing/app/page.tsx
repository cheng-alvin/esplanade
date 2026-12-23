import { Card, Heading, Link, Stack, Text } from "@esplanade/ui";

import { SignupForm } from "./SignupForm";
import styles from "./page.module.css";

const githubUrl = "https://github.com/cheng-alvin/esplanade";

const features = [
  {
    title: "Files and photos",
    body: "Send files and photos straight to a nearby device — encrypted in transit, with no upload step.",
  },
  {
    title: "Clipboard",
    body: "Copy on one device, paste on another. Your clipboard follows you across platforms.",
  },
  {
    title: "Device status",
    body: "See battery level and reachability for every device you own, in one place.",
  },
];

export default function Page() {
  return (
    <>
      <main>
        <div className={styles.shell}>
          <header className={styles.header}>
            <a className={styles.wordmark} href="/">
              Esplanade
            </a>
            <nav className={styles.nav} aria-label="Primary">
              <Link className={styles.navLink} href="#how-it-works">
                How it works
              </Link>
              <Link className={styles.navLink} href={githubUrl}>
                GitHub
              </Link>
            </nav>
          </header>

          <section className={styles.hero} aria-labelledby="hero-title">
            <Stack gap="lg">
              <Stack gap="md">
                <Heading level={1} id="hero-title" className={styles.heroTitle}>
                  Device continuity for every platform.
                </Heading>
                <Text variant="muted" className={styles.lede}>
                  Esplanade is a local-first continuity layer for the devices you own — file and
                  photo transfer, clipboard sync, and device status, direct between devices. No
                  cloud in the middle, no ecosystem to lock you in.
                </Text>
              </Stack>
              <div className={styles.signup}>
                <SignupForm />
              </div>
            </Stack>
          </section>

          <section
            id="how-it-works"
            className={styles.section}
            aria-labelledby="how-it-works-title"
          >
            <Stack gap="lg">
              <Heading level={2} id="how-it-works-title">
                What Esplanade does
              </Heading>
              <ul className={styles.features}>
                {features.map((feature) => (
                  <li key={feature.title}>
                    <Card className={styles.featureCard}>
                      <Stack gap="sm">
                        <Heading level={3}>{feature.title}</Heading>
                        <Text variant="muted">{feature.body}</Text>
                      </Stack>
                    </Card>
                  </li>
                ))}
              </ul>
              <Card variant="filled">
                <Stack gap="xs">
                  <Heading level={3}>Local-first by design</Heading>
                  <Text>
                    Everything moves directly between your devices, encrypted in transit. Nothing
                    routes through a cloud you don&apos;t control, and core features never depend on
                    an account.
                  </Text>
                </Stack>
              </Card>
            </Stack>
          </section>
        </div>
      </main>

      <footer className={styles.footer}>
        <div className={styles.shell}>
          <div className={styles.footerRow}>
            <Text variant="muted">Esplanade — local-first device continuity.</Text>
            <Link href={githubUrl}>GitHub</Link>
          </div>
        </div>
      </footer>
    </>
  );
}
