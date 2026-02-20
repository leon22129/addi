/**
 * TTEC miniRBAC - Pages Maintenance JavaScript
 * This file handles the functionality for the Pages maintenance page.
 */

document.addEventListener('DOMContentLoaded', function() {
    // DOM Elements
    const pagesTableBody = document.getElementById('pagesTableBody');
    const addPageBtn = document.getElementById('addPageBtn');
    const pageModal = document.getElementById('pageModal');
    const modalTitle = document.getElementById('modalTitle');
    const pageForm = document.getElementById('pageForm');
    const pageIdInput = document.getElementById('pageId');
    const pageNameInput = document.getElementById('pageName');
    const indexIdInput = document.getElementById('indexId');
    const bitIndexInput = document.getElementById('bitIndex');
    const descriptionInput = document.getElementById('description');
    const closeModalBtn = document.getElementById('closeModalBtn');
    const cancelBtn = document.getElementById('cancelBtn');
    const deleteModal = document.getElementById('deleteModal');
    const closeDeleteModalBtn = document.getElementById('closeDeleteModalBtn');
    const cancelDeleteBtn = document.getElementById('cancelDeleteBtn');
    const confirmDeleteBtn = document.getElementById('confirmDeleteBtn');

    let currentPageId = null;

    // Initialize the page
    init();

    function init() {
        // Load pages on page load
        loadPages();

        // Set up event listeners
        addPageBtn.addEventListener('click', showAddPageModal);
        closeModalBtn.addEventListener('click', closeModal);
        cancelBtn.addEventListener('click', closeModal);
        pageForm.addEventListener('submit', savePage);
        indexIdInput.addEventListener('input', updateBitIndex);
        closeDeleteModalBtn.addEventListener('click', closeDeleteModal);
        cancelDeleteBtn.addEventListener('click', closeDeleteModal);
        confirmDeleteBtn.addEventListener('click', deletePage);
    }

    /**
     * Loads all pages from the API and displays them in the table
     */
    function loadPages() {
        fetch('/addi/v1/auth/pages')
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch pages');
                }
                return response.json();
            })
            .then(data => {
                // Sort pages by IndexId
                const sortedPages = data.sort((a, b) => a.index_id - b.index_id);
                displayPages(sortedPages);
            })
            .catch(error => {
                console.error('Error loading pages:', error);
                pagesTableBody.innerHTML = `
                    <tr>
                        <td colspan="5" class="px-6 py-4 text-center text-red-500">
                            Error loading pages. Please try again.
                        </td>
                    </tr>
                `;
            });
    }

    /**
     * Displays the pages in the table
     * @param {Array} pages - The array of pages to display
     */
    function displayPages(pages) {
        if (pages.length === 0) {
            pagesTableBody.innerHTML = `
                <tr>
                    <td colspan="5" class="px-6 py-4 text-center text-gray-500">
                        No pages found. Click "Add New Page" to create one.
                    </td>
                </tr>
            `;
            return;
        }

        pagesTableBody.innerHTML = '';

        pages.forEach(page => {
            const row = document.createElement('tr');
            row.className = 'hover:bg-gray-50';

            row.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">${escapeHtml(page.page_name)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${page.index_id}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${page.bit_index}</div>
                </td>
                <td class="px-6 py-4">
                    <div class="text-sm text-gray-900">${escapeHtml(page.description || '')}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button class="text-primary-500 hover:text-primary-700 mr-3 edit-btn" data-id="${page.id}">
                        Edit
                    </button>
                    <button class="text-red-500 hover:text-red-700 delete-btn" data-id="${page.id}">
                        Delete
                    </button>
                </td>
            `;

            pagesTableBody.appendChild(row);
        });

        // Add event listeners to the edit and delete buttons
        document.querySelectorAll('.edit-btn').forEach(button => {
            button.addEventListener('click', () => {
                const pageId = button.getAttribute('data-id');
                editPage(pageId);
            });
        });

        document.querySelectorAll('.delete-btn').forEach(button => {
            button.addEventListener('click', () => {
                const pageId = button.getAttribute('data-id');
                showDeleteConfirmation(pageId);
            });
        });
    }

    /**
     * Shows the modal for adding a new page
     */
    function showAddPageModal() {
        modalTitle.textContent = 'Add New Page';
        pageIdInput.value = '';
        pageNameInput.value = '';
        indexIdInput.value = '';
        bitIndexInput.value = '';
        descriptionInput.value = '';
        currentPageId = null;

        pageModal.classList.remove('hidden');
    }

    /**
     * Shows the modal for editing an existing page
     * @param {string} pageId - The ID of the page to edit
     */
    function editPage(pageId) {
        fetch(`/addi/v1/auth/pages/${pageId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch page details');
                }
                return response.json();
            })
            .then(page => {
                modalTitle.textContent = 'Edit Page';
                pageIdInput.value = page.id;
                pageNameInput.value = page.page_name;
                indexIdInput.value = page.index_id;
                updateBitIndex(); // Calculate bit index based on index ID
                descriptionInput.value = page.description || '';
                currentPageId = page.id;

                pageModal.classList.remove('hidden');
            })
            .catch(error => {
                console.error('Error fetching page details:', error);
                alert('Failed to load page details. Please try again.');
            });
    }

    /**
     * Closes the page modal
     */
    function closeModal() {
        pageModal.classList.add('hidden');
    }

    /**
     * Updates the bit index based on the index ID
     */
    function updateBitIndex() {
        const indexId = parseInt(indexIdInput.value);
        if (!isNaN(indexId) && indexId >= 1 && indexId <= 60) {
            const bitIndex = 1 << (indexId + 4);
            bitIndexInput.value = bitIndex;
        } else {
            bitIndexInput.value = '';
        }
    }

    /**
     * Saves the page (create or update)
     * @param {Event} event - The form submit event
     */
    function savePage(event) {
        event.preventDefault();

        const indexId = parseInt(indexIdInput.value);
        if (isNaN(indexId) || indexId < 1 || indexId > 60) {
            alert('Index ID must be between 1 and 60');
            return;
        }

        const pageData = {
            page_name: pageNameInput.value,
            index_id: indexId,
            description: descriptionInput.value
            // Note: bit_index is calculated on the server side
        };

        const url = currentPageId 
            ? `/addi/v1/auth/pages/${currentPageId}` 
            : '/addi/v1/auth/pages';

        const method = currentPageId ? 'PUT' : 'POST';

        fetch(url, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(pageData)
        })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.message || 'Failed to save page');
                    });
                }
                return response.json();
            })
            .then(() => {
                closeModal();
                loadPages();
            })
            .catch(error => {
                console.error('Error saving page:', error);
                alert(error.message || 'Failed to save page. Please try again.');
            });
    }

    /**
     * Shows the delete confirmation modal
     * @param {string} pageId - The ID of the page to delete
     */
    function showDeleteConfirmation(pageId) {
        currentPageId = pageId;
        deleteModal.classList.remove('hidden');
    }

    /**
     * Closes the delete confirmation modal
     */
    function closeDeleteModal() {
        deleteModal.classList.add('hidden');
    }

    /**
     * Deletes the current page
     */
    function deletePage() {
        if (!currentPageId) {
            closeDeleteModal();
            return;
        }

        fetch(`/addi/v1/auth/pages/${currentPageId}`, {
            method: 'DELETE'
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to delete page');
                }
                closeDeleteModal();
                loadPages();
            })
            .catch(error => {
                console.error('Error deleting page:', error);
                alert('Failed to delete page. Please try again.');
                closeDeleteModal();
            });
    }

    /**
     * Escapes HTML to prevent XSS attacks
     * @param {string} unsafe - The unsafe string to escape
     * @returns {string} - The escaped string
     */
    function escapeHtml(unsafe) {
        if (!unsafe) return '';
        return unsafe
            .replace(/&/g, "&amp;")
            .replace(/</g, "&lt;")
            .replace(/>/g, "&gt;")
            .replace(/"/g, "&quot;")
            .replace(/'/g, "&#039;");
    }
});
