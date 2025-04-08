import type { ScanPass, PotentialMatchDetails } from './types';

declare global {
    interface Window {
        go: {
            main: {
                App: {
                    GetScanPasses(): Promise<ScanPass[]>;
                    GetScanPassDetails(id: number): Promise<ScanPass>;
                    GetPotentialMatches(scanPassID: number): Promise<PotentialMatchDetails[]>;
                    IgnorePotentialMatch(matchID: number): Promise<void>;
                    ArchivePotentialMatch(matchID: number): Promise<void>;
                    DeleteScanPass(id: number): Promise<void>;
                }
            }
        }
    }
} 