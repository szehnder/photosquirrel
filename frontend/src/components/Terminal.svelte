<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { StartFixedTerminalSession, ReadFixedTerminalOutput, SendFixedTerminalInput, StopFixedTerminalSession } from '../../wailsjs/go/app/App.js';
    import { Terminal } from 'xterm';
    import { FitAddon } from 'xterm-addon-fit';
    import 'xterm/css/xterm.css';

    export let height = '400px';
    export let width = '100%';
    export let defaultCommand: string = '';
    export let allowInput: boolean = false;

    let terminalContainer: HTMLDivElement;
    let terminal: Terminal;
    let fitAddon: FitAddon;
    let sessionID: string = '';
    let polling = false;

    async function pollOutput() {
        polling = true;
        console.log('Starting output polling for session:', sessionID);
        while (polling && sessionID) {
            try {
                const output = await ReadFixedTerminalOutput(sessionID);
                if (output) {
                    console.log('Received output length:', output.length);
                    terminal.write(output);
                } else {
                    // console.log('No output received');
                }
            } catch (e) {
                console.error('Error reading terminal output:', e);
            }
            await new Promise(r => setTimeout(r, 100));
        }
        console.log('Polling stopped for session:', sessionID);
    }

    onMount(async () => {
        terminal = new Terminal({
            cursorBlink: true,
            fontSize: 14,
            fontFamily: 'Monaco, Menlo, "Ubuntu Mono", monospace',
            theme: {
                background: '#1e1e1e',
                foreground: '#ffffff',
                cursor: '#ffffff',
            }
        });
        fitAddon = new FitAddon();
        terminal.loadAddon(fitAddon);
        terminal.open(terminalContainer);
        fitAddon.fit();
        window.addEventListener('resize', () => fitAddon.fit());

        if (defaultCommand) {
            console.log('Starting terminal session for command:', defaultCommand);
            try {
                sessionID = await StartFixedTerminalSession(defaultCommand);
                console.log('Terminal session started with ID:', sessionID);
                pollOutput();
            } catch (error) {
                console.error('Failed to start terminal session:', error);
                terminal.write('Error: Failed to start terminal session\r\n');
            }
        }

        if (allowInput) {
            terminal.onData(async (data) => {
                if (sessionID) {
                    await SendFixedTerminalInput(sessionID, data);
                }
            });
        }
    });

    onDestroy(async () => {
        polling = false;
        if (sessionID) {
            await StopFixedTerminalSession(sessionID);
        }
        if (terminal) terminal.dispose();
    });
</script>

<div class="terminal-container" style="height: {height}; width: {width};">
    <div bind:this={terminalContainer} class="terminal-xterm"></div>
</div>

<style>
    .terminal-container {
        background-color: #1e1e1e;
        border-radius: 0.5rem;
        overflow: hidden;
        border: 1px solid #333;
        font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
        color: #ffffff;
        height: 100%;
        width: 100%;
    }
    .terminal-xterm {
        height: 100%;
        width: 100%;
    }
    :global(.xterm) {
        height: 100%;
        padding: 0.5rem;
    }
    :global(.xterm-viewport) {
        overflow-y: auto;
    }
    :global(.xterm-screen) {
        height: 100%;
    }
</style> 