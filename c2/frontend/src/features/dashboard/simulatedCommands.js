import keylogFixture from "./fixtures/commands/keylog.json";
import rdpFixture from "./fixtures/commands/rdp.json";
import crackFixture from "./fixtures/commands/crack.json";
import pthFixture from "./fixtures/commands/pth.json";
import lootFixture from "./fixtures/commands/loot.json";
import phishFixture from "./fixtures/commands/phish.json";
import propagateFixture from "./fixtures/commands/propagate.json";
import privescFixture from "./fixtures/commands/privesc.json";
import syscallFixture from "./fixtures/commands/syscall.json";
import shellFixture from "./fixtures/commands/shell.json";
import whateverFixture from "./fixtures/commands/whatever.json";

const simulatedCommands = [
  { alias: "keylog", capability: "keylogging", label: "Journal clavier", sampleData: keylogFixture },
  { alias: "rdp", capability: "rdp", label: "Événement RDP", sampleData: rdpFixture },
  { alias: "crack", capability: "password_cracking", label: "Test simulé", sampleData: crackFixture },
  { alias: "pth", capability: "pass_the_hash", label: "Authentification fictive", sampleData: pthFixture },
  { alias: "loot", capability: "file_collection", label: "Inventaire fictif", sampleData: lootFixture },
  { alias: "phish", capability: "phishing", label: "Alerte de scénario", sampleData: phishFixture },
  { alias: "propagate", capability: "lateral_movement", label: "Événement réseau", sampleData: propagateFixture },
  { alias: "privesc", capability: "privilege_escalation", label: "Observation fictive", sampleData: privescFixture },
  { alias: "syscall", capability: "syscall", label: "Trace système", sampleData: syscallFixture },
  { alias: "shell", capability: "remote_shell", label: "Sortie fictive", sampleData: shellFixture },
  { alias: "whatever", capability: "whatever", label: "Événement personnalisé", sampleData: whateverFixture },
];

export default simulatedCommands;
