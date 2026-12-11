import {
  Block,
  Button,
  Card,
  EmptyState,
  Heading,
  Link,
  Navigation,
  Progress,
  Row,
  Separator,
  Spinner,
  Stack,
  Status,
  Tag,
  Text,
  VisuallyHidden,
} from "@esplanade/ui";

import { ControlsExample, DialogExample, FormExamples, MenuExample } from "./examples";
import styles from "./page.module.css";

export default function Page() {
  return (
    <main className={styles.page}>
      <Stack gap="xl">
        <Stack gap="md" className={styles.intro}>
          <Tag className={styles.kitTag}>@esplanade/ui</Tag>
          <Heading level={1}>Esplanade UI kit</Heading>
          <Text>
            A working reference for all 28 components, built with the same flat, monochrome
            primitives used by Esplanade web apps.
          </Text>
          <Text variant="muted">
            Controls are interactive. Light, dark, reduced-motion, and forced-color preferences
            come from the shared global styles.
          </Text>
        </Stack>

        <Separator />

        <section id="typography">
          <Stack gap="lg">
            <Stack direction="row" gap="sm" className={styles.wrap}>
              <Heading level={2}>Typography & layout</Heading>
              <Tag>8 components</Tag>
            </Stack>

            <div className={styles.grid}>
              <Card>
                <Stack gap="md">
                  <Heading level={3}>Card, Heading, Text & Link</Heading>
                  <Heading level={4}>Heading level 4</Heading>
                  <Heading level={5}>Heading level 5</Heading>
                  <Heading level={6}>Heading level 6</Heading>
                  <Text>Default text provides readable body copy.</Text>
                  <Text variant="muted">Muted text supports secondary information.</Text>
                  <Text variant="mono">Monospace text suits technical values.</Text>
                  <Text>
                    Jump to the <Link href="#controls">controls section</Link>.
                  </Text>
                </Stack>
              </Card>

              <Block>
                <Stack gap="sm">
                  <Heading level={3}>Block</Heading>
                  <Text>A compact bordered container for grouped content.</Text>
                </Stack>
              </Block>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Stack</Heading>
                  <Stack direction="row" gap="sm" className={styles.wrap}>
                    <Tag>Horizontal</Tag>
                    <Tag>Small gap</Tag>
                    <Tag>Wrapping</Tag>
                  </Stack>
                  <Stack gap="xs">
                    <Text>Vertical stack</Text>
                    <Text variant="muted">Extra-small gap</Text>
                  </Stack>
                </Stack>
              </Card>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Row</Heading>
                  <Stack gap="xs">
                    <Row>Static content row</Row>
                    <Row as="a" href="#forms">
                      Linked row
                    </Row>
                    <Row as="button" disabled>
                      Disabled button row
                    </Row>
                  </Stack>
                </Stack>
              </Card>
            </div>

            <Stack gap="sm">
              <Text>Separator</Text>
              <Separator />
              <Text variant="muted">A hairline division between content.</Text>
            </Stack>
          </Stack>
        </section>

        <Separator />

        <section id="controls">
          <Stack gap="lg">
            <Stack direction="row" gap="sm" className={styles.wrap}>
              <Heading level={2}>Controls</Heading>
              <Tag>4 components</Tag>
            </Stack>
            <ControlsExample />
          </Stack>
        </section>

        <Separator />

        <section id="forms">
          <Stack gap="lg">
            <Stack direction="row" gap="sm" className={styles.wrap}>
              <Heading level={2}>Forms</Heading>
              <Tag>6 components</Tag>
            </Stack>
            <FormExamples />
          </Stack>
        </section>

        <Separator />

        <section id="feedback">
          <Stack gap="lg">
            <Stack direction="row" gap="sm" className={styles.wrap}>
              <Heading level={2}>Feedback</Heading>
              <Tag>6 components</Tag>
            </Stack>

            <div className={styles.grid}>
              <Card>
                <Stack gap="md">
                  <Heading level={3}>Tag</Heading>
                  <Stack direction="row" gap="sm" className={styles.wrap}>
                    <Tag>Neutral</Tag>
                    <Tag tone="success">Success</Tag>
                    <Tag tone="warning">Warning</Tag>
                    <Tag tone="danger">Danger</Tag>
                  </Stack>
                </Stack>
              </Card>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Status</Heading>
                  <Stack direction="row" gap="sm" className={styles.wrap}>
                    <Status>Neutral</Status>
                    <Status tone="success">Connected</Status>
                    <Status tone="warning">Waiting</Status>
                    <Status tone="danger">Offline</Status>
                  </Stack>
                </Stack>
              </Card>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Progress</Heading>
                  <Stack gap="xs">
                    <Text id="photo-transfer-progress">Copying photos — 6 of 10</Text>
                    <Progress
                      className={styles.progress}
                      aria-labelledby="photo-transfer-progress"
                      value={6}
                      max={10}
                    />
                  </Stack>
                </Stack>
              </Card>

              <Card>
                <Stack gap="md">
                  <Heading level={3}>Spinner & VisuallyHidden</Heading>
                  <span role="status" className={styles.spinnerStatus}>
                    <Spinner />
                    <VisuallyHidden>Loading nearby devices</VisuallyHidden>
                    <span aria-hidden="true">Loading nearby devices</span>
                  </span>
                  <Text variant="muted">
                    The visible label is decorative; VisuallyHidden supplies the status name.
                  </Text>
                </Stack>
              </Card>
            </div>

            <EmptyState
              title="No devices found"
              description="Pair a nearby device to start sharing files and clipboard content."
              action={<Button>Pair a device</Button>}
            />
          </Stack>
        </section>

        <Separator />

        <section id="overlay-navigation">
          <Stack gap="lg">
            <Stack direction="row" gap="sm" className={styles.wrap}>
              <Heading level={2}>Overlay & navigation</Heading>
              <Tag>4 components</Tag>
            </Stack>

            <div className={styles.grid}>
              <DialogExample />
              <MenuExample />
              <Card>
                <Stack gap="md">
                  <Heading level={3}>Navigation</Heading>
                  <Navigation
                    aria-label="Demo sections"
                    current="#forms"
                    items={[
                      { href: "#typography", label: "Typography & layout" },
                      { href: "#controls", label: "Controls" },
                      { href: "#forms", label: "Forms" },
                      { href: "#feedback", label: "Feedback" },
                    ]}
                  />
                </Stack>
              </Card>
            </div>
          </Stack>
        </section>
      </Stack>
    </main>
  );
}
