<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { models, app } from '../../wailsjs/go/models';
    import { GetScanPasses, GetPotentialMatches, GetPotentialMatchesWithFilter, GetDuplicateClusters, GetDuplicateClustersWithFilter, GetClusterDetails, HandleClusterDecision, DeleteScanPass, GetScanImages, HandleDuplicateDecision, ClassifyScanImages, ClassifySelectedImages, GetActiveScan } from '../../wailsjs/go/app/App';
    import SmallButton from '../components/SmallIconButton.svelte';
    import ImagesGridTabulator from '../components/ImagesGridTabulator.svelte';
    import ImageComparisonModal from '../components/ImageComparisonModal.svelte';
    import ImageGrid from '../components/PotentialMatchGrid.svelte';
    import PotentialMatchGrid from '../components/PotentialMatchGrid.svelte';
    import Toast from '../components/Toast.svelte';
    import ImageDetailsModal from '../components/ImageDetailsModal.svelte';
    import WelcomeModal from '../components/WelcomeModal.svelte';
    import FlagButton from '../components/FlagButton.svelte';
    import ScanProgressIndicator from '../components/ScanProgressIndicator.svelte';
    import ScanConsoleModal from '../components/ScanConsoleModal.svelte';
    import DuplicateDetectionGuide from '../components/DuplicateDetectionGuide.svelte';
    import AICategorization from '../components/AICategorization.svelte';
    import PageSubHeader from '../components/PageSubHeader.svelte';
   

    let recentScans: models.ScanPass[] = [];
    let selectedScan: models.ScanPass | null = null;
    let matches: models.PotentialMatchDetails[] = [];
    let transformedMatches: models.PotentialMatchDetails[] = [];
    let clusters: app.ClusterSummary[] = [];
    let useClustering = true; // Flag to switch between clustering and legacy view
    let images: models.ImageFile[] = [];
    let totalImages = 0;
    let currentPage = 1;
    let pageSize = 20;
    let sortBy = 'filename';
    let sortOrder: 'asc' | 'desc' = 'asc';
    let loading = true;
    let error: string | null = null;
    let showDeleteDialog = false;
    let scanToDelete: models.ScanPass | null = null;
    let showMatchComparison = false;
    let selectedMatch: models.PotentialMatchDetails | null = null;
    let toastMessage = '';
    let toastType: 'success' | 'error' | 'info' = 'success';
    let showToast = false;
    let showResolvedDuplicates = false;
    let totalDuplicateCount = 0; // Total count including resolved
    let showImageDetails = false;
    let selectedImage: models.ImageFile | null = null;
    let showWelcome = false;
    let activeScan: models.ScanPass | null = null;
    let completedScan: models.ScanPass | null = null;
    let showConsole = false;
    let consoleActiveScan: models.ScanPass | null = null;
    let progressPollingInterval: number | null = null;
    let showScanDropdown = false;
    let scanStartedHandler: (() => Promise<void>) | null = null;
    let showDuplicateGuide = false;
    let showAIGuide = false;
    let showClusterDetails = false;
    let selectedCluster: app.ClusterSummary | null = null;
    let clusterDetails: app.ClusterDetails | null = null;
    let selectedImagesToKeep: number[] = [];
    let showArchiveConfirm = false;
    let dontShowArchiveAgain = false;

    function formatDate(dateInt: number): string {
        try {
            const date = new Date(dateInt);
            if (isNaN(date.getTime())) {
                return 'Invalid date';
            }
            const formatted = `${date.toLocaleDateString()} at ${date.toLocaleTimeString()}`;
            return formatted;
        } catch (e) {
            console.error('Error formatting date:', e);
            return 'Invalid date';
        }
    }

    function formatFileSize(bytes: number): string {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
        if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
        return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
    }

    function clickOutside(node: HTMLElement) {
        const handleClick = (event: MouseEvent) => {
            if (node && !node.contains(event.target as Node) && !event.defaultPrevented) {
                node.dispatchEvent(new CustomEvent('clickoutside'));
            }
        };

        document.addEventListener('click', handleClick, true);

        return {
            destroy() {
                document.removeEventListener('click', handleClick, true);
            }
        };
    }

    onMount( () => {
        console.log('Component mounted, loading scans...');
        try {
            // Check if we're running in Wails
            if (typeof window.go === 'undefined') {
                error = 'This application must be run with Wails. Please launch it using the desktop application.';
                loading = false;
                return;
            }

            console.log('Calling GetScanPasses...');
             GetScanPasses().then((scans: models.ScanPass[]) => {
                console.log('Got scan passes:', scans);
                loading = false;
                recentScans = scans;

                // Show welcome modal if no scans exist
                if (scans.length === 0) {
                    showWelcome = true;
                } else {
                    // Restore the selected scan from localStorage
                    const savedScanId = localStorage.getItem('selectedScanId');
                    if (savedScanId) {
                        const scan = scans.find((s: models.ScanPass) => s.id === parseInt(savedScanId));
                        if (scan) {
                            handleScanSelect(scan);
                        }
                    }
                }
                return scans;
            }).then(async () => {
                // Check for active scan first, only start polling if one exists
                await checkForActiveScan();
                if (activeScan) {
                    startProgressPolling();
                }

                // Listen for scan started events from the layout
                scanStartedHandler = async () => {
                    console.log('Received scanStarted event, checking for active scan...');
                    // Give the backend a moment to create the scan record
                    await new Promise(resolve => setTimeout(resolve, 100));
                    await checkForActiveScan();
                    if (activeScan && !progressPollingInterval) {
                        startProgressPolling();
                    }
                };
                window.addEventListener('scanStarted', scanStartedHandler);
            });
        } catch (e) {
            console.error('Error loading scans:', e);
            if (e instanceof Error && e.message.includes('Wails is not initialized')) {
                error = 'This application must be run with Wails. Please launch it using the desktop application.';
            } else {
                error = 'Failed to load recent scans: ' + (e instanceof Error ? e.message : String(e));
            }
            loading = false;
        }
    });

    onDestroy(() => {
        stopProgressPolling();
        if (scanStartedHandler) {
            window.removeEventListener('scanStarted', scanStartedHandler);
        }
    });

    let loadingMatches = false;

    async function loadScanClusters(scanId: number): Promise<void> {
        console.log('Loading clusters for scan:', scanId, 'showResolved:', showResolvedDuplicates);
        loadingMatches = true; // Show loading indicator
        try {
            const clusterData = await GetDuplicateClustersWithFilter(scanId, showResolvedDuplicates);
            console.log('Got clusters:', clusterData);
            clusters = clusterData;

            // Also fetch total count (including resolved) if not showing resolved
            if (!showResolvedDuplicates) {
                const allClusters = await GetDuplicateClustersWithFilter(scanId, true);
                totalDuplicateCount = allClusters.length;
            } else {
                totalDuplicateCount = clusterData.length;
            }
        } catch (e: unknown) {
            console.error('Error loading clusters:', e);
            error = 'Failed to load duplicate clusters: ' + (e instanceof Error ? e.message : String(e));
            throw e;
        } finally {
            loadingMatches = false;
        }
    }

    function loadScanMatches(scanId: number): Promise<void> {
        console.log('Loading matches for scan:', scanId, 'showResolved:', showResolvedDuplicates);
        loadingMatches = true; // Show loading indicator immediately
        return GetPotentialMatchesWithFilter(scanId, showResolvedDuplicates)
            .then((newMatches: models.PotentialMatchDetails[]) => {
                console.log('Got matches:', newMatches);
                console.log('Match details:', newMatches.map(m => ({
                    target_id: m.target_id,
                    match_id: m.match_id,
                    decision_type: m.decision_type,
                    selected_image_id: m.selected_image_id,
                    moved_image_id: m.moved_image_id
                })));
                // Sort matches by confidence descending
                newMatches.sort((a: models.PotentialMatchDetails, b: models.PotentialMatchDetails) => b.confidence - a.confidence);
                matches = newMatches;
                transformedMatches = newMatches;
            })
            .catch((e: unknown) => {
                console.error('Error loading matches:', e);
                error = 'Failed to load scan matches: ' + (e instanceof Error ? e.message : String(e));
                throw e; // Re-throw to propagate the error
            })
            .finally(() => {
                loadingMatches = false;
            });
    }

    function handleMatchClick(match: models.PotentialMatchDetails) {
        openMatchComparison(match);
    }

    function parseExifData(data: string | null | number[]): number[] {
        if (!data) return [];
        if (typeof data === 'string') {
            try {
                const parsed = JSON.parse(data);
                return Array.isArray(parsed) ? parsed.map(Number) : [];
            } catch {
                return [];
            }
        }
        return Array.isArray(data) ? data.map(Number) : [];
    }

    function loadScanImages(scanId: number): Promise<void> {
        console.log('Loading images for scan ID:', scanId, 'page:', currentPage, 'pageSize:', pageSize);
        return GetScanImages(scanId, currentPage, pageSize, sortBy, sortOrder)
            .then((response: models.GetScanImagesResponse) => {
                console.log('Scan Images Response:', {
                    total: response.total,
                    page: currentPage,
                    pageSize: pageSize,
                    imagesReceived: response.images?.length || 0,
                    images: response.images?.map((img: models.ImageFile) => ({
                        id: img.ID,
                        filename: img.filename,
                        size: formatFileSize(img.file_size),
                        path: img.file_path
                    })) || []
                });
                images = response.images || [];
                totalImages = response.total || 0;
                console.log('Images state updated:', {
                    imagesLength: images.length,
                    totalImages
                });
            })
            .catch((error: unknown) => {
                console.error('Error loading scan images:', error);
                error = 'Failed to load scan images: ' + (error instanceof Error ? error.message : String(error));
                throw error;
            });
    }

    function handleScanSelect(scan: models.ScanPass) {
        if (selectedScan?.id === scan.id) {
            // Already selected, just return (dropdown will close via the click handler)
            return;
        }

        // Select new scan
        selectedScan = scan;
        console.log('Selected scan:', selectedScan);
        localStorage.setItem('selectedScanId', scan.id.toString());
        currentPage = 1; // Reset to first page
        Promise.all([
            useClustering ? loadScanClusters(scan.id) : loadScanMatches(scan.id),
            loadScanImages(scan.id)
        ]).catch((e) => {
            console.error('Error loading scan data:', e);
            error = 'Failed to load scan data: ' + (e instanceof Error ? e.message : String(e));
        });
    }

    function handlePageChange(newPage: number) {
        if (newPage < 1 || newPage > Math.ceil(totalImages / pageSize)) return;
        currentPage = newPage;
        if (selectedScan) {
            loadScanImages(selectedScan.id)
                .catch((e) => {
                    console.error('Error loading page:', e);
                    error = 'Failed to load page: ' + (e instanceof Error ? e.message : String(e));
                });
        }
    }

    function handleSort(field: string) {
        if (sortBy === field) {
            sortOrder = sortOrder === 'asc' ? 'desc' : 'asc';
        } else {
            sortBy = field;
            sortOrder = 'asc';
        }
        if (selectedScan) {
            loadScanImages(selectedScan.id)
                .catch((e) => {
                    console.error('Error loading sorted data:', e);
                    error = 'Failed to load sorted data: ' + (e instanceof Error ? e.message : String(e));
                });
        }
    }

    async function handleDeleteScan(scan: models.ScanPass, event: MouseEvent) {
        event.stopPropagation(); // Prevent triggering the scan selection
        scanToDelete = scan;
        showDeleteDialog = true;
    }

    function confirmDelete() {
        if (!scanToDelete) return;
        
        const scanId = scanToDelete.id;
        DeleteScanPass(scanId)
            .then(() => {
                // Remove the deleted scan from the list
                recentScans = recentScans.filter(s => s.id !== scanId);
                // Clear selection if the deleted scan was selected
                if (selectedScan?.id === scanId) {
                    selectedScan = null;
                    matches = [];
                    images = [];
                    totalImages = 0;
                }
            })
            .catch((e: unknown) => {
                error = 'Failed to delete scan: ' + (e instanceof Error ? e.message : String(e));
            })
            .finally(() => {
                showDeleteDialog = false;
                scanToDelete = null;
            });
    }

    function cancelDelete() {
        showDeleteDialog = false;
        scanToDelete = null;
    }

    function openMatchComparison(match: models.PotentialMatchDetails) {
        selectedMatch = match;
        showMatchComparison = true;
    }

    function closeMatchComparison() {
        showMatchComparison = false;
        selectedMatch = null;
    }

    async function handleClusterClick(cluster: app.ClusterSummary) {
        console.log('Loading cluster details for cluster:', cluster.cluster_id);
        selectedCluster = cluster;
        try {
            clusterDetails = await GetClusterDetails(cluster.cluster_id);
            console.log('Loaded cluster details:', clusterDetails);
            selectedImagesToKeep = [clusterDetails.recommended_id]; // Default to recommendation
            // Don't show modal anymore - using master-detail layout instead
            // showClusterDetails = true;
        } catch (e) {
            console.error('Error loading cluster details:', e);
            toastMessage = 'Failed to load cluster details: ' + (e instanceof Error ? e.message : String(e));
            toastType = 'error';
            showToast = true;
        }
    }

    function closeClusterDetails() {
        showClusterDetails = false;
        selectedCluster = null;
        clusterDetails = null;
        selectedImagesToKeep = [];
    }

    function toggleImageSelection(imageId: number) {
        if (selectedImagesToKeep.includes(imageId)) {
            // Don't allow deselecting if it's the only one selected
            if (selectedImagesToKeep.length > 1) {
                selectedImagesToKeep = selectedImagesToKeep.filter(id => id !== imageId);
            }
        } else {
            selectedImagesToKeep = [...selectedImagesToKeep, imageId];
        }
    }

    async function handleArchiveCluster() {
        if (!clusterDetails || !selectedCluster || selectedImagesToKeep.length === 0) return;

        // Check if user has opted to skip confirmation
        const skipConfirm = localStorage.getItem('skipArchiveConfirm') === 'true';

        if (!skipConfirm) {
            // Show custom confirmation modal
            showArchiveConfirm = true;
            return;
        }

        // If skip confirmation is enabled, proceed directly
        await performArchiveCluster();
    }

    async function performArchiveCluster() {
        if (!clusterDetails || !selectedCluster || selectedImagesToKeep.length === 0) return;

        const clusterID = clusterDetails.cluster_id;
        const keptCount = selectedImagesToKeep.length;
        const duplicateCount = clusterDetails.members.length - keptCount;

        try {
            // Archive all images except the selected ones
            // For now, use the first selected image for the backend call
            // TODO: Backend may need updating to accept multiple images to keep
            await HandleClusterDecision(clusterID, selectedImagesToKeep[0], 'archive');

            toastMessage = keptCount === 1
                ? `Successfully archived ${duplicateCount} duplicate image${duplicateCount === 1 ? '' : 's'}!`
                : `Kept ${keptCount} images and archived ${duplicateCount} duplicate${duplicateCount === 1 ? '' : 's'}!`;
            toastType = 'success';
            showToast = true;

            // Close modal and refresh clusters
            closeClusterDetails();
            if (selectedScan) {
                await loadScanClusters(selectedScan.id);
            }
        } catch (e) {
            console.error('Error archiving cluster:', e);
            toastMessage = 'Failed to archive duplicates: ' + (e instanceof Error ? e.message : String(e));
            toastType = 'error';
            showToast = true;
        }
    }

    async function handleArchiveFromGrid(selectedImageIds: number[]) {
        if (!clusterDetails || selectedImageIds.length === 0) return;

        const clusterID = clusterDetails.cluster_id;
        const keptCount = selectedImageIds.length;
        const duplicateCount = clusterDetails.members.length - keptCount;

        // Check if user has opted to skip confirmation
        const skipConfirm = localStorage.getItem('skipArchiveConfirm') === 'true';

        if (!skipConfirm) {
            // Update the selected images and show confirmation
            selectedImagesToKeep = selectedImageIds;
            showArchiveConfirm = true;
            return;
        }

        // If skip confirmation is enabled, proceed directly
        try {
            // Archive all images except the selected ones
            await HandleClusterDecision(clusterID, selectedImageIds[0], 'archive');

            toastMessage = keptCount === 1
                ? `Successfully archived ${duplicateCount} duplicate image${duplicateCount === 1 ? '' : 's'}!`
                : `Kept ${keptCount} images and archived ${duplicateCount} duplicate${duplicateCount === 1 ? '' : 's'}!`;
            toastType = 'success';
            showToast = true;

            // Refresh clusters without closing detail view
            if (selectedScan) {
                await loadScanClusters(selectedScan.id);
            }

            // Clear cluster details to show the next cluster
            clusterDetails = null;
            selectedCluster = null;
        } catch (e) {
            console.error('Error archiving cluster:', e);
            toastMessage = 'Failed to archive duplicates: ' + (e instanceof Error ? e.message : String(e));
            toastType = 'error';
            showToast = true;
        }
    }

    function confirmArchiveCluster() {
        if (dontShowArchiveAgain) {
            localStorage.setItem('skipArchiveConfirm', 'true');
        }
        showArchiveConfirm = false;
        performArchiveCluster();
    }

    function cancelArchiveCluster() {
        showArchiveConfirm = false;
        dontShowArchiveAgain = false;
    }

    function toggleResolvedDuplicates() {
        // Note: showResolvedDuplicates is already updated by bind:checked
        if (selectedScan) {
            const loadPromise = useClustering ? loadScanClusters(selectedScan.id) : loadScanMatches(selectedScan.id);
            loadPromise.catch((e) => {
                console.error('Error reloading matches after filter change:', e);
                error = 'Failed to reload matches: ' + (e instanceof Error ? e.message : String(e));
            });
        }
    }

    async function handleMatchDecision(decision: 'keep-original' | 'keep-match' | 'keep-both') {
        if (!selectedMatch) return;

        // Validate that we have a valid target_id
        if (!selectedMatch.target_id || selectedMatch.target_id <= 0) {
            console.error('Invalid target_id for match decision:', selectedMatch.target_id);
            toastMessage = 'Error: Invalid match data. Please refresh and try again.';
            toastType = 'error';
            showToast = true;
            return;
        }

        // Capture match information before clearing it
        const matchInfo = {
            target_filename: selectedMatch.target_filename,
            match_filename: selectedMatch.match_filename,
            target_id: selectedMatch.target_id
        };

        try {
            // Call the backend function to handle the decision
            await HandleDuplicateDecision(selectedMatch.target_id, decision);
            
            // Refresh the matches to get updated data with moved/selected info
            if (selectedScan) {
                // Add a small delay to ensure the database transaction is committed
                await new Promise(resolve => setTimeout(resolve, 100));
                await (useClustering ? loadScanClusters(selectedScan.id) : loadScanMatches(selectedScan.id));
            }
            
            // Close the modal
            closeMatchComparison();
            
            // Show success toast with appropriate message
            let message = '';
            switch (decision) {
                case 'keep-original':
                    				message = `Kept original image. Moved "${matchInfo.match_filename}" to PhotoSquirrel-Duplicates folder.`;
                    break;
                case 'keep-match':
                    				message = `Kept matched image. Moved "${matchInfo.target_filename}" to PhotoSquirrel-Duplicates folder.`;
                    break;
                case 'keep-both':
                    message = 'Both images kept. Match archived.';
                    break;
            }
            
            toastMessage = message;
            toastType = 'success';
            showToast = true;
            
            console.log('Decision handled successfully:', decision);
        } catch (error) {
            console.error('Error handling decision:', error);

            const errorMessage = error instanceof Error ? error.message : String(error);

            // Handle specific error cases
            if (errorMessage.includes('record not found') || errorMessage.includes('not found')) {
                // This match may have already been processed or deleted
                toastMessage = 'This duplicate has already been processed. Refreshing the list...';
                toastType = 'info';

                // Refresh the matches list and close the modal
                if (selectedScan) {
                    await (useClustering ? loadScanClusters(selectedScan.id) : loadScanMatches(selectedScan.id));
                }
                closeMatchComparison();
            } else {
                // Other errors
                toastMessage = 'Failed to handle decision: ' + errorMessage;
                toastType = 'error';
            }

            showToast = true;
        }
    }

    function handleImageClick(image: models.ImageFile) {
        selectedImage = image;
        showImageDetails = true;
    }
    function closeImageDetails() {
        showImageDetails = false;
        selectedImage = null;
    }

    async function handleClassifySelected(imageIds: number[]) {
        console.log('Classifying selected images:', imageIds);

        try {
            // Convert number[] to uint[] for Go
            const uintIds = imageIds.map(id => id as any);
            await ClassifySelectedImages(uintIds);

            toastMessage = `Classification queued for ${imageIds.length} selected image${imageIds.length === 1 ? '' : 's'}`;
            toastType = 'success';
            showToast = true;

            // Refresh the images to show updated classifications after a short delay
            setTimeout(() => {
                if (selectedScan) {
                    loadScanImages(selectedScan.id);
                }
            }, 1000);
        } catch (error) {
            console.error('Failed to classify selected images:', error);
            toastMessage = `Failed to classify selected images: ${error}`;
            toastType = 'error';
            showToast = true;
        }
    }

    async function handleReclassifyImage(imageId: number) {
        console.log('Reclassifying image:', imageId);

        try {
            // Use the same function but with a single image
            await ClassifySelectedImages([imageId as any]);

            toastMessage = 'Image reclassification queued successfully';
            toastType = 'success';
            showToast = true;

            // Refresh the images to show updated classification after a short delay
            setTimeout(() => {
                if (selectedScan) {
                    loadScanImages(selectedScan.id);
                }
            }, 1000);
        } catch (error) {
            console.error('Failed to reclassify image:', error);
            toastMessage = `Failed to reclassify image: ${error}`;
            toastType = 'error';
            showToast = true;
        }
    }

    function handleClassifyAll() {
        if (!selectedScan) return;
        
        console.log('Classifying all images in scan pass:', selectedScan.id);
        ClassifyScanImages(selectedScan.id)
            .then(() => {
                console.log('Classification started successfully');
                toastMessage = `Started classification for all images in scan pass ${selectedScan?.id}`;
                toastType = 'success';
                showToast = true;
                
                // Refresh the images to show updated classifications
                if (selectedScan) {
                    loadScanImages(selectedScan.id);
                }
            })
            .catch((error: unknown) => {
                console.error('Error starting classification:', error);
                toastMessage = 'Failed to start classification: ' + (error instanceof Error ? error.message : String(error));
                toastType = 'error';
                showToast = true;
            });
    }

    function handleWelcomeGetStarted() {
        showWelcome = false;
        // Dispatch a custom event to tell the layout to open the scan modal
        window.dispatchEvent(new CustomEvent('openScanModal'));
    }

    function handleWelcomeClose() {
        showWelcome = false;
    }

    function startProgressPolling() {
        if (progressPollingInterval) {
            clearInterval(progressPollingInterval);
        }

        progressPollingInterval = setInterval(checkForActiveScan, 2000); // Poll every 2 seconds
        checkForActiveScan(); // Check immediately
    }

    function stopProgressPolling() {
        if (progressPollingInterval) {
            clearInterval(progressPollingInterval);
            progressPollingInterval = null;
        }
    }

    async function checkForActiveScan() {
        try {
            const active = await GetActiveScan();
            if (active) {
                // Check if the current scan has completed since last poll
                if (activeScan && activeScan.id === active.id) {
                    // Check if this update shows completion
                    const finishedTime = active.finished_time;
                    const isFinished = finishedTime &&
                        finishedTime !== '0001-01-01T00:00:00Z' &&
                        finishedTime !== '0001-01-01T00:00:00.000Z' &&
                        new Date(finishedTime).getTime() > 0;

                    if (isFinished) {
                        // Scan just completed, move to completed state
                        completedScan = active;
                        activeScan = null;
                        await refreshScanList();
                        return;
                    }
                }

                const wasInactive = !activeScan;
                activeScan = active;
                completedScan = null; // Clear completed scan when new one starts

                // Start polling if we just detected a new scan
                if (wasInactive) {
                    startProgressPolling();
                }

                // Update scan data if we already have it in recentScans
                const existingIndex = recentScans.findIndex(s => s.id === active.id);
                if (existingIndex >= 0) {
                    recentScans[existingIndex] = active;
                } else {
                    // Add to recent scans if not already there
                    recentScans = [active, ...recentScans];
                }
            } else {
                // No active scan - if we had one, check if it completed
                if (activeScan) {
                    // Since GetActiveScan stopped returning it, it likely completed
                    // Get the latest scan data to check completion
                    try {
                        const scans = await GetScanPasses();
                        const lastScan = scans.find(s => s.id === activeScan.id);
                        if (lastScan && lastScan.finished_time) {
                            completedScan = lastScan;
                        }
                    } catch (err) {
                        console.error('Error fetching scan passes:', err);
                    }
                    await refreshScanList();
                }
                activeScan = null;
                // Stop polling when no active scan
                stopProgressPolling();
            }
        } catch (error) {
            console.error('Error checking for active scan:', error);
        }
    }

    async function refreshScanList() {
        try {
            const scans = await GetScanPasses();
            recentScans = scans;
        } catch (error) {
            console.error('Error refreshing scan list:', error);
        }
    }

    function handleShowConsole(scanId: number) {
        const scan = recentScans.find(s => s.id === scanId) || activeScan;
        if (scan) {
            consoleActiveScan = scan;
            showConsole = true;
        }
    }

    function handleCloseConsole() {
        showConsole = false;
        consoleActiveScan = null;
    }

    function handleCompletedScanSelect(scan: models.ScanPass) {
        // Select the completed scan and clear the completed state
        handleScanSelect(scan);
        completedScan = null;
    }
</script>

<div class="page-wrapper">
    <!-- Page Sub-Header -->
    <PageSubHeader
        title="Home"
        subtitle="Select a scan to review potential duplicates"
    >
        <div slot="controls" class="flex items-center gap-2 flex-nowrap">
            <div
                class="scan-selector-container"
                use:clickOutside
                on:clickoutside={() => showScanDropdown = false}
            >
                <button
                    class="scan-selector-btn {showScanDropdown ? 'active' : ''}"
                    on:click={() => showScanDropdown = !showScanDropdown}
                >
                    <svg class="w-4 h-4 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
                    </svg>
                    <span class="scan-selector-text">
                        {#if selectedScan}
                            {selectedScan.target.split('/').pop() || selectedScan.target} - {formatDate(selectedScan.start_time)}
                        {:else}
                            Select a scan...
                        {/if}
                    </span>
                    <svg class="dropdown-arrow flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
                    </svg>
                </button>

                {#if showScanDropdown}
                    <div class="scan-dropdown-menu">
                        {#if recentScans.length === 0}
                            <div class="scan-dropdown-empty">
                                <p class="text-gray-500 dark:text-gray-400 text-sm">No scans available</p>
                            </div>
                        {:else}
                            <button
                                class="scan-dropdown-item {selectedScan === null ? 'active' : ''}"
                                on:click={() => {
                                    selectedScan = null;
                                    matches = [];
                                    images = [];
                                    totalImages = 0;
                                    showScanDropdown = false;
                                }}
                            >
                                <div class="scan-item-content">
                                    <div class="scan-item-header">
                                        <span class="scan-item-name">No selection</span>
                                    </div>
                                    <div class="scan-item-meta text-xs text-gray-500 dark:text-gray-400">
                                        Clear current selection
                                    </div>
                                </div>
                            </button>
                            {#each recentScans as scan}
                                <button
                                    class="scan-dropdown-item {selectedScan?.id === scan.id ? 'active' : ''}"
                                    on:click={() => {
                                        handleScanSelect(scan);
                                        showScanDropdown = false;
                                    }}
                                >
                                    <div class="scan-item-content">
                                        <div class="scan-item-header">
                                            <span class="scan-item-name">{scan.target.split('/').pop()}</span>
                                            <span class="scan-item-count">{scan.image_count} images</span>
                                        </div>
                                        <div class="scan-item-meta">
                                            <span class="scan-item-path">{scan.target}</span>
                                        </div>
                                        <div class="scan-item-meta text-xs text-gray-500 dark:text-gray-400">
                                            {formatDate(scan.start_time)}
                                            {#if scan.end_time}
                                                • Completed
                                            {:else}
                                                • In Progress
                                            {/if}
                                        </div>
                                    </div>
                                </button>
                            {/each}
                        {/if}
                    </div>
                {/if}
            </div>
            <SmallButton
                    onClick={() => {
                        GetScanPasses().then((scans) => {
                            recentScans = scans;
                        });
                    }}
                    color="text-white"
                    icon="mdi:refresh"
                    title="Refresh scan list"
                />
            {#if selectedScan}
                <SmallButton
                    onClick={() => {
                        if (selectedScan) {
                            handleDeleteScan(selectedScan, new MouseEvent('click'));
                        }
                    }}
                    color="text-white"
                    icon="mdi:delete"
                    title="Delete scan"
                />
            {/if}
        </div>
    </PageSubHeader>
    {#if showMatchComparison && selectedMatch}
    <div class="fixed inset-0 z-50 border-2 border-gray-200 dark:border-gray-700">
        <ImageComparisonModal
            match={selectedMatch}
            onClose={closeMatchComparison}
            onDecision={handleMatchDecision}
        />
    </div>
    {/if}

    <!-- Cluster Details Modal -->
    {#if showClusterDetails && clusterDetails}
    <div class="cluster-modal-overlay">
        <div class="cluster-modal-content">
            <!-- Header -->
            <div class="cluster-modal-header">
                <div>
                    <h2 class="cluster-modal-title">
                        Cluster {clusterDetails.cluster_id} - {clusterDetails.members.length} Images
                    </h2>
                    <p class="cluster-modal-subtitle">
                        Click images to select which ones to keep (at least 1 required)
                    </p>
                </div>
                <button
                    class="cluster-close-button"
                    on:click={closeClusterDetails}
                >
                    <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path>
                    </svg>
                </button>
            </div>

            <!-- Body -->
            <div class="cluster-modal-body">
                <div class="cluster-images-grid">
                    {#each clusterDetails.members.sort((a, b) => b.ID === clusterDetails.recommended_id ? 1 : a.ID === clusterDetails.recommended_id ? -1 : 0) as image}
                        {@const isRecommended = image.ID === clusterDetails.recommended_id}
                        {@const isSelected = selectedImagesToKeep.includes(image.ID)}
                        {@const resolution = image.width && image.height ? `${image.width}×${image.height}` : 'Unknown'}
                        {@const megapixels = image.width && image.height ? ((image.width * image.height) / 1000000).toFixed(1) + 'MP' : ''}
                        {@const hasExif = image.exif_data && image.exif_data.length > 0}

                        <button
                            class="cluster-image-card {isRecommended ? 'recommended' : ''} {isSelected && !isRecommended ? 'selected-only' : ''}"
                            on:click={() => toggleImageSelection(image.ID)}
                        >
                            <!-- Badge Container - Fixed height to prevent layout shift -->
                            <div class="cluster-image-badge-container">
                                {#if isRecommended}
                                    <div class="cluster-image-badge recommended">
                                        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                                            <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/>
                                        </svg>
                                        RECOMMENDED
                                    </div>
                                {/if}
                            </div>

                            <!-- Image Thumbnail -->
                            <div class="cluster-image-thumbnail {isRecommended ? 'recommended' : ''}">
                                {#if image.thumbnail_base64}
                                    <img
                                        src="data:image/jpeg;base64,{image.thumbnail_base64}"
                                        alt={image.filename}
                                        class="w-full h-full object-cover"
                                    />
                                {:else}
                                    <span class="cluster-no-thumbnail">No thumbnail</span>
                                {/if}

                                <!-- Selection Checkmark Overlay -->
                                {#if isSelected}
                                    <div class="selection-checkmark-overlay">
                                        <div class="selection-checkmark-circle">
                                            <svg class="selection-checkmark-icon" fill="currentColor" viewBox="0 0 20 20">
                                                <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
                                            </svg>
                                        </div>
                                    </div>
                                {/if}

                                <!-- Flag Button -->
                                <div class="cluster-flag-button-container" on:click|stopPropagation>
                                    <div class="cluster-flag-button-wrapper">
                                        <FlagButton imageFileId={image.ID} size="md" />
                                    </div>
                                </div>
                            </div>

                            <!-- Filename -->
                            <div class="cluster-image-filename" title={image.filename}>
                                {image.filename}
                            </div>

                            <!-- Quality Metrics -->
                            <div class="cluster-image-metrics">
                                <div class="cluster-metric">
                                    <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"/>
                                    </svg>
                                    <span>{resolution}</span>
                                    {#if megapixels}
                                        <span class="cluster-metric-separator">•</span>
                                        <span>{megapixels}</span>
                                    {/if}
                                </div>

                                <div class="cluster-metric">
                                    <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z"/>
                                    </svg>
                                    <span>{formatFileSize(image.file_size)}</span>
                                </div>

                                {#if hasExif}
                                    <div class="cluster-metric exif">
                                        <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
                                            <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
                                        </svg>
                                        <span>Has EXIF</span>
                                    </div>
                                {/if}
                            </div>
                        </button>
                    {/each}
                </div>
            </div>

            <!-- Footer -->
            <div class="cluster-modal-footer">
                <div class="cluster-modal-legend">
                    <span class="cluster-legend-item">
                        <svg class="legend-icon star-icon" fill="currentColor" viewBox="0 0 20 20">
                            <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/>
                        </svg>
                        Green border = Recommended (highest quality)
                    </span>
                    <span class="cluster-legend-item">
                        <svg class="legend-icon check-icon" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
                        </svg>
                        Checkmark = Selected to keep
                    </span>
                </div>
                <div class="cluster-modal-actions">
                    <button
                        class="cluster-action-button archive"
                        on:click={handleArchiveCluster}
                    >
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 8h14M5 8a2 2 0 110-4h14a2 2 0 110 4M5 8v10a2 2 0 002 2h10a2 2 0 002-2V8m-9 4h4"/>
                        </svg>
                        Keep Selected ({selectedImagesToKeep.length}) & Archive Others
                    </button>
                    <button
                        class="cluster-action-button cancel"
                        on:click={closeClusterDetails}
                    >
                        Cancel
                    </button>
                </div>
            </div>
        </div>
    </div>
    {/if}

    <!-- Archive Confirmation Modal -->
    {#if showArchiveConfirm && clusterDetails && selectedImagesToKeep.length > 0}
        {@const keptCount = selectedImagesToKeep.length}
        {@const duplicateCount = clusterDetails.members.length - keptCount}
        {@const keptImages = clusterDetails.members.filter(img => selectedImagesToKeep.includes(img.ID))}
        {@const allKeptAreRecommended = selectedImagesToKeep.length === 1 && selectedImagesToKeep[0] === clusterDetails.recommended_id}
        {@const recommendedIsKept = selectedImagesToKeep.includes(clusterDetails.recommended_id)}

        <div class="archive-modal-overlay">
            <!-- Backdrop -->
            <button
                class="archive-modal-backdrop"
                on:click={cancelArchiveCluster}
                on:keydown={(e) => e.key === 'Escape' && cancelArchiveCluster()}
                aria-label="Close confirmation dialog"
            ></button>

            <!-- Modal -->
            <div class="archive-modal-container">
                <div class="archive-modal-content">
                    <div class="archive-modal-header">
                        <h3 class="archive-modal-title">
                            {#if allKeptAreRecommended}
                                ✓ Confirm Archive
                            {:else if !recommendedIsKept}
                                ⚠️ Warning: Recommended Image Not Selected
                            {:else}
                                Confirm Archive
                            {/if}
                        </h3>
                    </div>
                    <div class="archive-modal-body">
                        <p class="archive-modal-message">
                            {#if keptCount === 1}
                                Archive <strong>{duplicateCount}</strong> duplicate image{duplicateCount === 1 ? '' : 's'} and keep <strong>"{keptImages[0]?.filename}"</strong>?
                            {:else}
                                Keep <strong>{keptCount}</strong> images and archive <strong>{duplicateCount}</strong> duplicate{duplicateCount === 1 ? '' : 's'}?
                                <ul class="kept-images-list">
                                    {#each keptImages as img}
                                        <li>{img.filename}</li>
                                    {/each}
                                </ul>
                            {/if}
                        </p>

                        {#if allKeptAreRecommended}
                            <div class="archive-modal-info recommended">
                                <svg class="info-icon" fill="currentColor" viewBox="0 0 20 20">
                                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"/>
                                </svg>
                                <p>You're keeping the recommended (highest quality) image.</p>
                            </div>
                        {:else if !recommendedIsKept}
                            <div class="archive-modal-info warning">
                                <svg class="info-icon" fill="currentColor" viewBox="0 0 20 20">
                                    <path fill-rule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/>
                                </svg>
                                <p>The recommended (highest quality) image will be archived. Consider keeping it instead.</p>
                            </div>
                        {:else if keptCount > 1}
                            <div class="archive-modal-info recommended">
                                <svg class="info-icon" fill="currentColor" viewBox="0 0 20 20">
                                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"/>
                                </svg>
                                <p>You're keeping {keptCount} images including the recommended one.</p>
                            </div>
                        {/if}

                        <p class="archive-modal-detail">
                            Archived files will be moved to a <code>.duplicates</code> folder and can be restored later.
                        </p>

                        <label class="archive-modal-checkbox">
                            <input type="checkbox" bind:checked={dontShowArchiveAgain} />
                            <span>Don't show this confirmation again</span>
                        </label>
                    </div>
                    <div class="archive-modal-actions">
                        <button
                            class="archive-modal-button cancel"
                            on:click={cancelArchiveCluster}
                        >
                            Cancel
                        </button>
                        <button
                            class="archive-modal-button confirm"
                            on:click={confirmArchiveCluster}
                        >
                            Archive Duplicates
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}

    <!-- Toast Notification -->
    <Toast 
        message={toastMessage}
        type={toastType}
        show={showToast}
        on:close={() => showToast = false}
    />
    <!-- Content area with its own scrolling context -->
    <div class="flex-1 overflow-auto">
        <div class="p-4">
            <!-- Progress indicator for active or completed scan -->
            {#if activeScan}
                <ScanProgressIndicator
                    activeScan={activeScan}
                    onShowConsole={handleShowConsole}
                    onSelectScan={handleScanSelect}
                />
            {:else if completedScan}
                <ScanProgressIndicator
                    activeScan={completedScan}
                    onShowConsole={handleShowConsole}
                    onSelectScan={handleCompletedScanSelect}
                />
            {/if}

            {#if loading}
                <div class="card p-4">
                    <p>Loading scans...</p>
                </div>
            {:else if error}
                <div class="card p-4 variant-filled-error">
                    <p>{error}</p>
                </div>
            {:else}
                {#if selectedScan}
                    {#if useClustering ? totalDuplicateCount > 0 : (matches.length > 0 || showResolvedDuplicates)}
                    <div class="section-header">
                        <h2>{useClustering ? 'Duplicate Images' : 'Potential Matches'}</h2>
                        <button
                            class="help-button"
                            on:click={() => showDuplicateGuide = true}
                            title="Learn how duplicate detection works"
                            aria-label="Learn how duplicate detection works"
                        >
                            ?
                        </button>
                    </div>
                    <div class="mb-4 flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
                        <span class="text-sm text-gray-600 dark:text-gray-400 whitespace-nowrap">
                            {useClustering ? clusters.length : matches.length} {useClustering ? (clusters.length === 1 ? 'group' : 'groups') : (matches.length === 1 ? 'match' : 'matches')} found
                        </span>
                        <label class="flex items-center gap-2 cursor-pointer">
                            <input
                                type="checkbox"
                                bind:checked={showResolvedDuplicates}
                                on:change={toggleResolvedDuplicates}
                                class="checkbox"
                            />
                            <span class="whitespace-nowrap">Show resolved {useClustering ? 'duplicates' : 'duplicates'}</span>
                        </label>
                    </div>
                    {#if loadingMatches || (useClustering ? clusters.length > 0 : matches.length > 0)}
                        <PotentialMatchGrid
                            matches={useClustering ? [] : transformedMatches}
                            clusters={useClustering ? clusters : []}
                            useClustering={useClustering}
                            onMatchClick={handleMatchClick}
                            onClusterClick={handleClusterClick}
                            loading={loadingMatches}
                            clusterDetails={clusterDetails}
                            onArchiveCluster={handleArchiveFromGrid}
                        />
                    {:else}
                        <div class="card p-4 bg-green-50 dark:bg-green-900/20 border-green-200 dark:border-green-700">
                            {#if !showResolvedDuplicates && totalDuplicateCount > 0}
                                <div class="flex items-start gap-3">
                                    <svg class="w-6 h-6 text-green-600 dark:text-green-400 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                                        <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"/>
                                    </svg>
                                    <div>
                                        <p class="font-semibold text-green-800 dark:text-green-200">All {totalDuplicateCount} duplicate {totalDuplicateCount === 1 ? 'group has' : 'groups have'} been resolved!</p>
                                        <p class="text-sm text-green-700 dark:text-green-300 mt-1">Check the "Show resolved {useClustering ? 'clusters' : 'duplicates'}" box above to review your decisions.</p>
                                    </div>
                                </div>
                            {:else}
                                <p>No {showResolvedDuplicates ? 'resolved' : 'pending'} {useClustering ? 'clusters' : 'matches'} found.</p>
                            {/if}
                        </div>
                    {/if}
                    {/if}

                    <div class="section-header">
                        <h2>All Images</h2>
                        <button
                            class="categorize-button"
                            on:click={handleClassifyAll}
                        >
                            <svg class="button-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <circle cx="12" cy="12" r="10"/>
                                <path d="M12 16v-4M12 8h.01"/>
                            </svg>
                            <span>Categorize All Images</span>
                        </button>
                        <button
                            class="help-button"
                            on:click={() => showAIGuide = true}
                            title="Learn about AI categorization"
                            aria-label="Learn about AI categorization"
                        >
                            ?
                        </button>
                    </div>
                    <ImagesGridTabulator
                        {images}
                        {currentPage}
                        {pageSize}
                        {sortBy}
                        {sortOrder}
                        onPageChange={handlePageChange}
                        onSort={handleSort}
                        onImageClick={handleImageClick}
                        onClassifySelected={handleClassifySelected}
                        onReclassifyImage={handleReclassifyImage}
                    />
                    {#if showImageDetails && selectedImage}
                        <div class="fixed inset-0 z-50 border-2 border-gray-200 dark:border-gray-700">
                            <ImageDetailsModal image={selectedImage} onClose={closeImageDetails} />
                        </div>
                    {/if}
                {:else}
                    <div class="card p-4">
                        <div class="empty-state">
                            <h3>🏁 Ready to get started?</h3>
                            <p>📁 Click "Scan Folder for Images" above to analyze your photos</p>
                            <p>🔍 We'll find duplicates and organize everything for you</p>
                            <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">⏱️ Most folders take just a few minutes to analyze</p>
                        </div>
                    </div>
                {/if}
            {/if}

         
        </div>
    </div>

    {#if showDeleteDialog}
        <div class="delete-modal-overlay">
            <!-- Backdrop -->
            <button
                class="delete-modal-backdrop"
                on:click={cancelDelete}
                on:keydown={(e) => e.key === 'Escape' && cancelDelete()}
                aria-label="Close delete confirmation dialog"
            ></button>

            <!-- Modal -->
            <div class="delete-modal-container">
                <div class="delete-modal-content">
                    <div class="delete-modal-header">
                        <h3 class="delete-modal-title">⚠️ Delete Analysis</h3>
                    </div>
                    <div class="delete-modal-body">
                        <p class="delete-modal-message">
                            Are you sure you want to delete the analysis for <strong>"{scanToDelete?.target}"</strong>?
                        </p>
                        <p class="delete-modal-warning">
                            This action cannot be undone.
                        </p>
                    </div>
                    <div class="delete-modal-actions">
                        <button
                            class="delete-modal-button cancel"
                            on:click={cancelDelete}
                        >
                            Cancel
                        </button>
                        <button
                            class="delete-modal-button delete"
                            on:click={confirmDelete}
                        >
                            Delete
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}

    {#if showWelcome}
        <WelcomeModal
            onGetStarted={handleWelcomeGetStarted}
            onClose={handleWelcomeClose}
        />
    {/if}

    {#if showConsole && consoleActiveScan}
        <ScanConsoleModal
            scanPass={consoleActiveScan}
            onClose={handleCloseConsole}
        />
    {/if}

    <!-- Help Modals -->
    <DuplicateDetectionGuide
        bind:isOpen={showDuplicateGuide}
    />

    <AICategorization
        bind:isOpen={showAIGuide}
    />
</div>

<style>
    /* Scan Selector Styles */
    .scan-selector-container {
        position: relative;
    }

    .scan-selector-btn {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        background: white;
        border: 1px solid #e5e7eb;
        border-radius: 0.5rem;
        color: #111827;
        font-size: 0.875rem;
        font-weight: 500;
        cursor: pointer;
        transition: all 0.15s ease;
        min-width: 300px;
        max-width: 500px;
    }

    .scan-selector-btn:hover {
        background-color: #f9fafb;
        border-color: #d1d5db;
    }

    .scan-selector-btn.active {
        background-color: #f9fafb;
        border-color: #9333ea;
    }

    .scan-selector-text {
        flex: 1;
        text-align: left;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .dropdown-arrow {
        width: 0.75rem;
        height: 0.75rem;
        transition: transform 0.2s ease;
    }

    .scan-selector-btn.active .dropdown-arrow {
        transform: rotate(180deg);
    }

    .scan-dropdown-menu {
        position: absolute;
        top: calc(100% + 0.5rem);
        left: 0;
        right: 0;
        background: white;
        border-radius: 0.5rem;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1), 0 4px 6px rgba(0, 0, 0, 0.05);
        border: 1px solid rgba(0, 0, 0, 0.1);
        max-height: 400px;
        overflow-y: auto;
        z-index: 1100;
        animation: dropdownFadeIn 0.15s ease-out;
    }

    .scan-dropdown-empty {
        padding: 1rem;
        text-align: center;
    }

    .scan-dropdown-item {
        width: 100%;
        display: block;
        padding: 0.75rem 1rem;
        text-align: left;
        background: transparent;
        border: none;
        border-bottom: 1px solid rgba(0, 0, 0, 0.05);
        cursor: pointer;
        transition: all 0.15s ease;
    }

    .scan-dropdown-item:last-child {
        border-bottom: none;
    }

    .scan-dropdown-item:hover {
        background-color: #f3f4f6;
    }

    .scan-dropdown-item.active {
        background-color: #faf5ff;
        border-left: 3px solid #9333ea;
    }

    .scan-item-content {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .scan-item-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 1rem;
    }

    .scan-item-name {
        font-weight: 600;
        color: #111827;
        font-size: 0.875rem;
    }

    .scan-item-count {
        font-size: 0.75rem;
        color: #6b7280;
        background: #f3f4f6;
        padding: 0.125rem 0.5rem;
        border-radius: 0.25rem;
        white-space: nowrap;
    }

    .scan-item-meta {
        font-size: 0.75rem;
        color: #6b7280;
    }

    .scan-item-path {
        font-family: 'Courier New', monospace;
        font-size: 0.75rem;
        color: #9333ea;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        display: block;
    }

    /* Dark theme */
    :global(.dark-theme) .scan-selector-btn {
        background: #374151;
        border-color: #4b5563;
        color: #e5e7eb;
    }

    :global(.dark-theme) .scan-selector-btn:hover {
        background-color: #4b5563;
        border-color: #6b7280;
    }

    :global(.dark-theme) .scan-selector-btn.active {
        background-color: #4b5563;
        border-color: #c4b5fd;
    }

    :global(.dark-theme) .scan-dropdown-menu {
        background: #374151;
        border-color: #4b5563;
    }

    :global(.dark-theme) .scan-dropdown-item:hover {
        background-color: #4b5563;
    }

    :global(.dark-theme) .scan-dropdown-item.active {
        background-color: #312e81;
        border-left-color: #c4b5fd;
    }

    :global(.dark-theme) .scan-item-name {
        color: #f3f4f6;
    }

    :global(.dark-theme) .scan-item-count {
        background: #4b5563;
        color: #9ca3af;
    }

    :global(.dark-theme) .scan-item-path {
        color: #c4b5fd;
    }

    /* Delete Modal Styles */
    .delete-modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        z-index: 1000;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .delete-modal-backdrop {
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.6);
        backdrop-filter: blur(4px);
        border: none;
        cursor: pointer;
    }

    .delete-modal-container {
        position: relative;
        z-index: 1001;
        width: 100%;
        max-width: 450px;
        margin: 0 1rem;
    }

    .delete-modal-content {
        background-color: var(--color-bg-1, #ffffff);
        border-radius: 0.75rem;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.15);
        overflow: hidden;
        border: 1px solid var(--color-border, #e2e8f0);
    }

    .delete-modal-header {
        background: linear-gradient(135deg, #dc2626, #ef4444);
        color: white;
        padding: 1.25rem 1.5rem;
        border-bottom: 1px solid rgba(255, 255, 255, 0.1);
    }

    .delete-modal-title {
        margin: 0;
        font-size: 1.25rem;
        font-weight: 600;
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .delete-modal-body {
        padding: 1.5rem;
    }

    .delete-modal-message {
        margin: 0 0 1rem 0;
        color: var(--color-text, #1a1a1a);
        line-height: 1.5;
        font-size: 1rem;
    }

    .delete-modal-warning {
        margin: 0;
        color: var(--color-text-muted, #6b7280);
        font-size: 0.875rem;
        font-style: italic;
    }

    .delete-modal-actions {
        padding: 1rem 1.5rem 1.5rem;
        display: flex;
        gap: 0.75rem;
        justify-content: flex-end;
        background-color: var(--color-bg-2, #f8fafc);
        border-top: 1px solid var(--color-border, #e2e8f0);
    }

    .delete-modal-button {
        padding: 0.75rem 1.5rem;
        border-radius: 0.5rem;
        border: none;
        cursor: pointer;
        font-weight: 600;
        font-size: 0.875rem;
        transition: all 0.2s;
        min-width: 100px;
    }

    .delete-modal-button.cancel {
        background-color: var(--color-bg-1, #ffffff);
        color: var(--color-text, #1a1a1a);
        border: 1px solid var(--color-border, #e2e8f0);
    }

    .delete-modal-button.cancel:hover {
        background-color: var(--color-bg-2, #f8fafc);
        border-color: var(--color-text-muted, #6b7280);
    }

    .delete-modal-button.delete {
        background: linear-gradient(135deg, #dc2626, #ef4444);
        color: white;
        box-shadow: 0 2px 8px rgba(220, 38, 38, 0.3);
    }

    .delete-modal-button.delete:hover {
        background: linear-gradient(135deg, #b91c1c, #dc2626);
        transform: translateY(-1px);
        box-shadow: 0 4px 12px rgba(220, 38, 38, 0.4);
    }

    /* Dark theme support */
    :global(.dark-theme) .delete-modal-content {
        background-color: #1a1a1a;
        border-color: #404040;
    }

    :global(.dark-theme) .delete-modal-actions {
        background-color: #2d2d2d;
        border-color: #404040;
    }

    :global(.dark-theme) .delete-modal-button.cancel {
        background-color: #2d2d2d;
        color: #ffffff;
        border-color: #404040;
    }

    :global(.dark-theme) .delete-modal-button.cancel:hover {
        background-color: #404040;
        border-color: #666666;
    }

    /* Mobile responsiveness */
    @media (max-width: 640px) {
        .delete-modal-container {
            margin: 0 0.5rem;
        }

        .delete-modal-header,
        .delete-modal-body,
        .delete-modal-actions {
            padding-left: 1rem;
            padding-right: 1rem;
        }

        .delete-modal-actions {
            flex-direction: column;
        }

        .delete-modal-button {
            width: 100%;
        }
    }

    /* Archive Modal Styles */
    .archive-modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        z-index: 10500;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .archive-modal-backdrop {
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.6);
        backdrop-filter: blur(4px);
        border: none;
        cursor: pointer;
    }

    .archive-modal-container {
        position: relative;
        z-index: 10501;
        width: 100%;
        max-width: 500px;
        margin: 0 1rem;
    }

    .archive-modal-content {
        background-color: var(--color-bg-1, #ffffff);
        border-radius: 0.75rem;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.15);
        overflow: hidden;
        border: 1px solid var(--color-border, #e2e8f0);
    }

    .archive-modal-header {
        background: linear-gradient(135deg, #16a34a, #15803d);
        color: white;
        padding: 1.25rem 1.5rem;
        border-bottom: 1px solid rgba(255, 255, 255, 0.1);
    }

    .archive-modal-header .archive-modal-title {
        margin: 0;
        font-size: 1.25rem;
        font-weight: 600;
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .archive-modal-body {
        padding: 1.5rem;
    }

    .archive-modal-message {
        margin: 0 0 1rem 0;
        color: var(--color-text, #1a1a1a);
        line-height: 1.5;
        font-size: 1rem;
    }

    .kept-images-list {
        margin-top: 0.75rem;
        margin-bottom: 0;
        padding-left: 1.5rem;
        list-style-type: disc;
        font-size: 0.875rem;
        max-height: 150px;
        overflow-y: auto;
    }

    .kept-images-list li {
        margin: 0.25rem 0;
        color: var(--color-text-muted, #6b7280);
    }

    :global(.dark-theme) .kept-images-list li {
        color: #9ca3af;
    }

    .archive-modal-info {
        display: flex;
        align-items: flex-start;
        gap: 0.75rem;
        padding: 1rem;
        border-radius: 0.5rem;
        margin-bottom: 1rem;
    }

    .archive-modal-info.recommended {
        background-color: #f0fdf4;
        border: 1px solid #86efac;
    }

    .archive-modal-info.warning {
        background-color: #fef3c7;
        border: 1px solid #fbbf24;
    }

    :global(.dark-theme) .archive-modal-info.recommended {
        background-color: rgba(34, 197, 94, 0.1);
        border-color: #4ade80;
    }

    :global(.dark-theme) .archive-modal-info.warning {
        background-color: rgba(251, 191, 36, 0.1);
        border-color: #fbbf24;
    }

    .archive-modal-info .info-icon {
        width: 1.25rem;
        height: 1.25rem;
        flex-shrink: 0;
        margin-top: 0.125rem;
    }

    .archive-modal-info.recommended .info-icon {
        color: #16a34a;
    }

    .archive-modal-info.warning .info-icon {
        color: #d97706;
    }

    :global(.dark-theme) .archive-modal-info.recommended .info-icon {
        color: #4ade80;
    }

    :global(.dark-theme) .archive-modal-info.warning .info-icon {
        color: #fbbf24;
    }

    .archive-modal-info p {
        margin: 0;
        font-size: 0.875rem;
        line-height: 1.5;
    }

    .archive-modal-info.recommended p {
        color: #15803d;
    }

    .archive-modal-info.warning p {
        color: #92400e;
    }

    :global(.dark-theme) .archive-modal-info.recommended p {
        color: #4ade80;
    }

    :global(.dark-theme) .archive-modal-info.warning p {
        color: #fbbf24;
    }

    .archive-modal-detail {
        margin: 0 0 1.25rem 0;
        color: var(--color-text-muted, #6b7280);
        font-size: 0.875rem;
        line-height: 1.5;
    }

    .archive-modal-detail code {
        background-color: #f3f4f6;
        padding: 0.125rem 0.375rem;
        border-radius: 0.25rem;
        font-family: monospace;
        font-size: 0.875rem;
    }

    :global(.dark-theme) .archive-modal-detail code {
        background-color: #374151;
    }

    .archive-modal-checkbox {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        cursor: pointer;
        padding: 0.75rem;
        background-color: #f9fafb;
        border-radius: 0.5rem;
        border: 1px solid #e5e7eb;
    }

    .archive-modal-checkbox:hover {
        background-color: #f3f4f6;
    }

    :global(.dark-theme) .archive-modal-checkbox {
        background-color: #2d2d2d;
        border-color: #404040;
    }

    :global(.dark-theme) .archive-modal-checkbox:hover {
        background-color: #404040;
    }

    .archive-modal-checkbox input[type="checkbox"] {
        width: 1rem;
        height: 1rem;
        cursor: pointer;
    }

    .archive-modal-checkbox span {
        font-size: 0.875rem;
        font-weight: 500;
        color: var(--color-text, #1a1a1a);
    }

    :global(.dark-theme) .archive-modal-checkbox span {
        color: #e5e7eb;
    }

    .archive-modal-actions {
        padding: 1rem 1.5rem 1.5rem;
        display: flex;
        gap: 0.75rem;
        justify-content: flex-end;
        background-color: var(--color-bg-2, #f8fafc);
        border-top: 1px solid var(--color-border, #e2e8f0);
    }

    :global(.dark-theme) .archive-modal-actions {
        background-color: #2d2d2d;
        border-color: #404040;
    }

    .archive-modal-button {
        padding: 0.75rem 1.5rem;
        border-radius: 0.5rem;
        border: none;
        cursor: pointer;
        font-weight: 600;
        font-size: 0.875rem;
        transition: all 0.2s;
        min-width: 100px;
    }

    .archive-modal-button.cancel {
        background-color: var(--color-bg-1, #ffffff);
        color: var(--color-text, #1a1a1a);
        border: 1px solid var(--color-border, #e2e8f0);
    }

    .archive-modal-button.cancel:hover {
        background-color: var(--color-bg-2, #f8fafc);
        border-color: var(--color-text-muted, #6b7280);
    }

    :global(.dark-theme) .archive-modal-button.cancel {
        background-color: #2d2d2d;
        color: #ffffff;
        border-color: #404040;
    }

    :global(.dark-theme) .archive-modal-button.cancel:hover {
        background-color: #404040;
        border-color: #666666;
    }

    .archive-modal-button.confirm {
        background: linear-gradient(135deg, #16a34a, #15803d);
        color: white;
        box-shadow: 0 2px 8px rgba(22, 163, 74, 0.3);
    }

    .archive-modal-button.confirm:hover {
        background: linear-gradient(135deg, #15803d, #166534);
        transform: translateY(-1px);
        box-shadow: 0 4px 12px rgba(22, 163, 74, 0.4);
    }

    /* Mobile responsiveness for archive modal */
    @media (max-width: 640px) {
        .archive-modal-container {
            margin: 0 0.5rem;
        }

        .archive-modal-header,
        .archive-modal-body,
        .archive-modal-actions {
            padding-left: 1rem;
            padding-right: 1rem;
        }

        .archive-modal-actions {
            flex-direction: column;
        }

        .archive-modal-button {
            width: 100%;
        }
    }

    .empty-state {
        text-align: center;
        padding: 2rem;
    }

    .empty-state h3 {
        font-size: 1.2rem;
        font-weight: 600;
        margin-bottom: 1rem;
        color: #374151;
    }

    :global(.dark-theme) .empty-state h3 {
        color: #e5e7eb;
    }

    .empty-state p {
        margin-bottom: 0.5rem;
        color: #6b7280;
    }

    :global(.dark-theme) .empty-state p {
        color: #9ca3af;
    }

    /* Section headers and help buttons */
    .section-header {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        margin-bottom: 1rem;
        flex-wrap: wrap;
    }

    .section-header h2 {
        margin: 0;
        font-size: 1.25rem;
        font-weight: 600;
        color: var(--color-text, #1a1a1a);
    }

    .categorize-button {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        background: linear-gradient(135deg, #10b981, #059669);
        color: white;
        border: none;
        border-radius: 0.375rem;
        font-size: 0.875rem;
        font-weight: 600;
        cursor: pointer;
        transition: all 0.2s ease;
        box-shadow: 0 2px 4px rgba(16, 185, 129, 0.2);
    }

    .categorize-button:hover {
        background: linear-gradient(135deg, #059669, #047857);
        transform: translateY(-1px);
        box-shadow: 0 4px 8px rgba(16, 185, 129, 0.3);
    }

    .button-icon {
        width: 1.25rem;
        height: 1.25rem;
        flex-shrink: 0;
    }

    .help-button {
        background: linear-gradient(135deg, #3b82f6, #1d4ed8);
        color: white !important;
        border: none;
        border-radius: 50%;
        width: 24px;
        height: 24px;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        font-size: 0.875rem;
        font-weight: 600;
        transition: all 0.2s ease;
        flex-shrink: 0;
        text-shadow: none;
    }

    .help-button:hover {
        background: linear-gradient(135deg, #1d4ed8, #1e3a8a);
        transform: translateY(-1px);
        box-shadow: 0 2px 8px rgba(59, 130, 246, 0.4);
    }

    :global(.dark-theme) .section-header h2 {
        color: #e5e7eb;
    }

    /* Page layout */
    .page-wrapper {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    .controls-wrapper {
        display: flex;
        gap: 1rem;
        align-items: center;
        flex-wrap: wrap;
    }

    .controls-wrapper select {
        min-width: 200px;
        max-width: 400px;
    }

    /* Cluster Details Modal Styles */
    .cluster-modal-overlay {
        position: fixed;
        inset: 0;
        z-index: 10000;
        background-color: rgba(0, 0, 0, 0.5);
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 1rem;
    }

    .cluster-modal-content {
        background-color: white;
        border-radius: 0.5rem;
        box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
        max-width: 72rem;
        width: 100%;
        max-height: 90vh;
        overflow: hidden;
        display: flex;
        flex-direction: column;
        position: relative;
        z-index: 10001;
    }

    :global(.dark-theme) .cluster-modal-content {
        background-color: #1f2937;
    }

    .cluster-modal-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 1.5rem;
        border-bottom: 1px solid #e5e7eb;
    }

    :global(.dark-theme) .cluster-modal-header {
        border-bottom-color: #374151;
    }

    .cluster-modal-title {
        font-size: 1.5rem;
        font-weight: 700;
        color: #111827;
        margin: 0;
    }

    :global(.dark-theme) .cluster-modal-title {
        color: white;
    }

    .cluster-modal-subtitle {
        font-size: 0.875rem;
        color: #6b7280;
        margin-top: 0.25rem;
        margin-bottom: 0;
    }

    :global(.dark-theme) .cluster-modal-subtitle {
        color: #9ca3af;
    }

    .cluster-close-button {
        color: #9ca3af;
        transition: color 0.2s;
        background: none;
        border: none;
        cursor: pointer;
        padding: 0;
    }

    .cluster-close-button:hover {
        color: #6b7280;
    }

    :global(.dark-theme) .cluster-close-button:hover {
        color: #d1d5db;
    }

    .cluster-modal-body {
        flex: 1;
        overflow-y: auto;
        padding: 1.5rem;
    }

    .cluster-images-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 1rem;
    }

    @media (min-width: 768px) {
        .cluster-images-grid {
            grid-template-columns: repeat(3, 1fr);
        }
    }

    @media (min-width: 1024px) {
        .cluster-images-grid {
            grid-template-columns: repeat(4, 1fr);
        }
    }

    .cluster-image-card {
        border: 2px solid #e5e7eb;
        border-radius: 0.5rem;
        padding: 0.75rem;
        transition: all 0.2s;
        text-align: left;
        width: 100%;
        background: transparent;
        cursor: pointer;
    }

    .cluster-image-card:hover {
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .cluster-image-card {
        border-color: #374151;
    }

    .cluster-image-card.selected-only {
        border-color: #3b82f6;
        border-width: 2px;
        background-color: #eff6ff;
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .cluster-image-card.selected-only {
        border-color: #60a5fa;
        background-color: rgba(59, 130, 246, 0.2);
    }

    .cluster-image-card.recommended {
        border-color: #22c55e;
        border-width: 3px;
        background-color: #f0fdf4;
    }

    .cluster-image-card.recommended:hover {
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .cluster-image-card.recommended {
        border-color: #4ade80;
        background-color: rgba(34, 197, 94, 0.2);
    }

    .cluster-image-card:not(.selected-only):not(.recommended):hover {
        border-color: #d1d5db;
    }

    :global(.dark-theme) .cluster-image-card:not(.selected-only):not(.recommended):hover {
        border-color: #6b7280;
    }

    /* Selection checkmark overlay */
    .selection-checkmark-overlay {
        position: absolute;
        top: 8px;
        left: 8px;
        z-index: 20;
        pointer-events: none;
    }

    .selection-checkmark-circle {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        background: linear-gradient(135deg, #3b82f6, #2563eb);
        display: flex;
        align-items: center;
        justify-content: center;
        box-shadow: 0 4px 12px rgba(59, 130, 246, 0.4);
        border: 3px solid white;
    }

    :global(.dark-theme) .selection-checkmark-circle {
        border-color: #1f2937;
        background: linear-gradient(135deg, #60a5fa, #3b82f6);
    }

    .selection-checkmark-icon {
        width: 24px;
        height: 24px;
        color: white;
    }

    .cluster-image-badge-container {
        margin-bottom: 0.5rem;
        height: 1.5rem;
        display: flex;
        align-items: center;
    }

    .cluster-image-badge {
        display: flex;
        align-items: center;
        gap: 0.25rem;
        font-size: 0.75rem;
        font-weight: 600;
    }

    .cluster-image-badge.recommended {
        color: #16a34a;
        font-weight: 600;
    }

    :global(.dark-theme) .cluster-image-badge.recommended {
        color: #4ade80;
    }

    .cluster-image-thumbnail {
        aspect-ratio: 1;
        background-color: #f3f4f6;
        border-radius: 0.25rem;
        margin-bottom: 0.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        overflow: hidden;
        position: relative;
    }

    :global(.dark-theme) .cluster-image-thumbnail {
        background-color: #374151;
    }


    .cluster-no-thumbnail {
        color: #9ca3af;
    }

    .cluster-flag-button-container {
        position: absolute;
        top: 0.5rem;
        right: 0.5rem;
        z-index: 10;
    }

    .cluster-flag-button-wrapper {
        background-color: rgba(255, 255, 255, 0.9);
        border-radius: 50%;
        padding: 0;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.25);
        transition: all 0.2s ease;
        border: 2px solid rgba(0, 0, 0, 0.08);
        display: flex;
        align-items: center;
        justify-content: center;
        width: 1.75rem;
        height: 1.75rem;
        overflow: hidden;
    }

    .cluster-flag-button-wrapper:hover {
        background-color: rgba(255, 255, 255, 1);
        transform: scale(1.1);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
        border-color: rgba(251, 191, 36, 0.3);
    }

    :global(.dark-theme) .cluster-flag-button-wrapper {
        background-color: rgba(31, 41, 55, 0.9);
        border-color: rgba(255, 255, 255, 0.15);
    }

    :global(.dark-theme) .cluster-flag-button-wrapper:hover {
        background-color: rgba(31, 41, 55, 1);
        border-color: rgba(251, 191, 36, 0.3);
    }

    /* Make the heart icon larger and more visible in cluster modal */
    .cluster-flag-button-wrapper :global(.flag-button) {
        padding: 0;
        width: 100%;
        height: 100%;
        border-radius: 50%;
    }

    .cluster-flag-button-wrapper :global(.flag-button svg) {
        width: 1.25rem;
        height: 1.25rem;
    }

    .cluster-image-filename {
        font-size: 0.75rem;
        font-weight: 500;
        color: #374151;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        margin-bottom: 0.25rem;
    }

    :global(.dark-theme) .cluster-image-filename {
        color: #d1d5db;
    }

    .cluster-image-metrics {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .cluster-metric {
        display: flex;
        align-items: center;
        gap: 0.25rem;
        font-size: 0.75rem;
        color: #6b7280;
    }

    :global(.dark-theme) .cluster-metric {
        color: #9ca3af;
    }

    .cluster-metric.exif {
        color: #16a34a;
    }

    :global(.dark-theme) .cluster-metric.exif {
        color: #4ade80;
    }

    .cluster-metric-separator {
        color: #9ca3af;
    }

    .cluster-modal-footer {
        padding: 1.5rem;
        border-top: 1px solid #e5e7eb;
    }

    :global(.dark-theme) .cluster-modal-footer {
        border-top-color: #374151;
    }

    .cluster-modal-legend {
        font-size: 0.875rem;
        color: #6b7280;
        margin-bottom: 1rem;
        display: flex;
        flex-wrap: wrap;
        gap: 1.5rem;
        align-items: center;
    }

    :global(.dark-theme) .cluster-modal-legend {
        color: #9ca3af;
    }

    .cluster-legend-item {
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .legend-icon {
        width: 1.25rem;
        height: 1.25rem;
        flex-shrink: 0;
    }

    .star-icon {
        color: #22c55e;
    }

    :global(.dark-theme) .star-icon {
        color: #4ade80;
    }

    .check-icon {
        color: #3b82f6;
    }

    :global(.dark-theme) .check-icon {
        color: #60a5fa;
    }

    .cluster-modal-actions {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 0.75rem;
    }

    .cluster-action-button {
        padding: 0.625rem 1.5rem;
        border-radius: 0.5rem;
        font-weight: 600;
        transition: all 0.2s;
        cursor: pointer;
        border: none;
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .cluster-action-button.archive {
        background: linear-gradient(to right, #16a34a, #15803d);
        color: white;
        box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
    }

    .cluster-action-button.archive:hover {
        background: linear-gradient(to right, #15803d, #166534);
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    .cluster-action-button.cancel {
        background-color: #e5e7eb;
        color: #1f2937;
    }

    .cluster-action-button.cancel:hover {
        background-color: #d1d5db;
    }

    :global(.dark-theme) .cluster-action-button.cancel {
        background-color: #374151;
        color: #e5e7eb;
    }

    :global(.dark-theme) .cluster-action-button.cancel:hover {
        background-color: #4b5563;
    }
</style> 