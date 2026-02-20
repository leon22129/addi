/**
 * TTEC miniRBAC - Roles Maintenance JavaScript
 * This file handles the functionality for the Roles maintenance page.
 */

document.addEventListener('DOMContentLoaded', function() {
    // DOM Elements - Roles
    const rolesTableBody = document.getElementById('rolesTableBody');
    const addRoleBtn = document.getElementById('addRoleBtn');
    const roleModal = document.getElementById('roleModal');
    const roleModalTitle = document.getElementById('roleModalTitle');
    const roleForm = document.getElementById('roleForm');
    const roleIdInput = document.getElementById('roleId');
    const roleNameInput = document.getElementById('roleName');
    const closeRoleModalBtn = document.getElementById('closeRoleModalBtn');
    const cancelRoleBtn = document.getElementById('cancelRoleBtn');
    const deleteRoleModal = document.getElementById('deleteRoleModal');
    const closeDeleteRoleModalBtn = document.getElementById('closeDeleteRoleModalBtn');
    const cancelDeleteRoleBtn = document.getElementById('cancelDeleteRoleBtn');
    const confirmDeleteRoleBtn = document.getElementById('confirmDeleteRoleBtn');

    // DOM Elements - Role Details
    const roleDetailsSection = document.getElementById('roleDetailsSection');
    const roleDetailsTitle = document.getElementById('roleDetailsTitle');
    const roleDetailsTableBody = document.getElementById('roleDetailsTableBody');
    const addRoleDetailBtn = document.getElementById('addRoleDetailBtn');
    const closeRoleDetailsBtn = document.getElementById('closeRoleDetailsBtn');
    const roleDetailModal = document.getElementById('roleDetailModal');
    const roleDetailModalTitle = document.getElementById('roleDetailModalTitle');
    const roleDetailForm = document.getElementById('roleDetailForm');
    const roleDetailIdInput = document.getElementById('roleDetailId');
    const roleDetailRoleIdInput = document.getElementById('roleDetailRoleId');
    const pageIdSelect = document.getElementById('pageId');
    const crudValueInput = document.getElementById('crudValue');
    const pageValueInput = document.getElementById('pageValue');
    const closeRoleDetailModalBtn = document.getElementById('closeRoleDetailModalBtn');
    const cancelRoleDetailBtn = document.getElementById('cancelRoleDetailBtn');
    const deleteRoleDetailModal = document.getElementById('deleteRoleDetailModal');
    const closeDeleteRoleDetailModalBtn = document.getElementById('closeDeleteRoleDetailModalBtn');
    const cancelDeleteRoleDetailBtn = document.getElementById('cancelDeleteRoleDetailBtn');
    const confirmDeleteRoleDetailBtn = document.getElementById('confirmDeleteRoleDetailBtn');

    // State variables
    let currentRoleId = null;
    let currentRoleDetailId = null;
    let pages = []; // Will store all pages for the dropdown

    // Initialize the page
    init();

    function init() {
        // Load roles on page load
        loadRoles();
        
        // Load pages for the dropdown
        loadPages();

        // Set up event listeners - Roles
        addRoleBtn.addEventListener('click', showAddRoleModal);
        closeRoleModalBtn.addEventListener('click', closeRoleModal);
        cancelRoleBtn.addEventListener('click', closeRoleModal);
        roleForm.addEventListener('submit', saveRole);
        closeDeleteRoleModalBtn.addEventListener('click', closeDeleteRoleModal);
        cancelDeleteRoleBtn.addEventListener('click', closeDeleteRoleModal);
        confirmDeleteRoleBtn.addEventListener('click', deleteRole);

        // Set up event listeners - Role Details
        closeRoleDetailsBtn.addEventListener('click', closeRoleDetails);
        addRoleDetailBtn.addEventListener('click', showAddRoleDetailModal);
        closeRoleDetailModalBtn.addEventListener('click', closeRoleDetailModal);
        cancelRoleDetailBtn.addEventListener('click', closeRoleDetailModal);
        roleDetailForm.addEventListener('submit', saveRoleDetail);
        closeDeleteRoleDetailModalBtn.addEventListener('click', closeDeleteRoleDetailModal);
        cancelDeleteRoleDetailBtn.addEventListener('click', closeDeleteRoleDetailModal);
        confirmDeleteRoleDetailBtn.addEventListener('click', deleteRoleDetail);
    }

    /**
     * Loads all roles from the API and displays them in the table
     */
    function loadRoles() {
        fetch('/addi/v1/auth/roles')
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch roles');
                }
                return response.json();
            })
            .then(data => {
                displayRoles(data);
            })
            .catch(error => {
                console.error('Error loading roles:', error);
                rolesTableBody.innerHTML = `
                    <tr>
                        <td colspan="4" class="px-6 py-4 text-center text-red-500">
                            Error loading roles. Please try again.
                        </td>
                    </tr>
                `;
            });
    }

    /**
     * Loads all pages from the API for the dropdown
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
                pages = data;
                populatePageDropdown();
            })
            .catch(error => {
                console.error('Error loading pages:', error);
            });
    }

    /**
     * Populates the page dropdown in the role detail form
     */
    function populatePageDropdown() {
        // Clear existing options except the first one
        while (pageIdSelect.options.length > 1) {
            pageIdSelect.remove(1);
        }

        // Add pages to dropdown
        pages.forEach(page => {
            const option = document.createElement('option');
            option.value = page.id;
            option.textContent = page.page_name;
            pageIdSelect.appendChild(option);
        });
    }

    /**
     * Displays the roles in the table
     * @param {Array} roles - The array of roles to display
     */
    function displayRoles(roles) {
        if (roles.length === 0) {
            rolesTableBody.innerHTML = `
                <tr>
                    <td colspan="4" class="px-6 py-4 text-center text-gray-500">
                        No roles found. Click "Add New Role" to create one.
                    </td>
                </tr>
            `;
            return;
        }

        rolesTableBody.innerHTML = '';

        roles.forEach(role => {
            const row = document.createElement('tr');
            row.className = 'hover:bg-gray-50';

            const createdAt = new Date(role.created_at).toLocaleString();
            const updatedAt = new Date(role.updated_at).toLocaleString();

            row.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">${escapeHtml(role.role_name)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${createdAt}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${updatedAt}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button class="text-primary-500 hover:text-primary-700 mr-3 details-btn" data-id="${role.id}" data-name="${escapeHtml(role.role_name)}">
                        Details
                    </button>
                    <button class="text-primary-500 hover:text-primary-700 mr-3 edit-role-btn" data-id="${role.id}">
                        Edit
                    </button>
                    <button class="text-red-500 hover:text-red-700 delete-role-btn" data-id="${role.id}">
                        Delete
                    </button>
                </td>
            `;

            rolesTableBody.appendChild(row);
        });

        // Add event listeners to the buttons
        document.querySelectorAll('.edit-role-btn').forEach(button => {
            button.addEventListener('click', () => {
                const roleId = button.getAttribute('data-id');
                editRole(roleId);
            });
        });

        document.querySelectorAll('.delete-role-btn').forEach(button => {
            button.addEventListener('click', () => {
                const roleId = button.getAttribute('data-id');
                showDeleteRoleConfirmation(roleId);
            });
        });

        document.querySelectorAll('.details-btn').forEach(button => {
            button.addEventListener('click', () => {
                const roleId = button.getAttribute('data-id');
                const roleName = button.getAttribute('data-name');
                showRoleDetails(roleId, roleName);
            });
        });
    }

    /**
     * Shows the role details section and loads the details for the selected role
     * @param {string} roleId - The ID of the role to show details for
     * @param {string} roleName - The name of the role
     */
    function showRoleDetails(roleId, roleName) {
        currentRoleId = roleId;
        roleDetailsTitle.textContent = `Details for Role: ${roleName}`;
        roleDetailsSection.classList.remove('hidden');
        
        // Set the role ID for adding new details
        roleDetailRoleIdInput.value = roleId;
        
        // Load role details
        loadRoleDetails(roleId);
    }

    /**
     * Loads the details for a specific role
     * @param {string} roleId - The ID of the role to load details for
     */
    function loadRoleDetails(roleId) {
        // Use query parameter to filter by role_id
        fetch(`/addi/v1/auth/roles_detail?role_id=${roleId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch role details');
                }
                return response.json();
            })
            .then(data => {
                displayRoleDetails(data);
            })
            .catch(error => {
                console.error('Error loading role details:', error);
                roleDetailsTableBody.innerHTML = `
                    <tr>
                        <td colspan="4" class="px-6 py-4 text-center text-red-500">
                            Error loading role details. Please try again.
                        </td>
                    </tr>
                `;
            });
    }

    /**
     * Displays the role details in the table
     * @param {Array} roleDetails - The array of role details to display
     */
    function displayRoleDetails(roleDetails) {
        if (roleDetails.length === 0) {
            roleDetailsTableBody.innerHTML = `
                <tr>
                    <td colspan="4" class="px-6 py-4 text-center text-gray-500">
                        No details found for this role. Click "Add Detail" to create one.
                    </td>
                </tr>
            `;
            return;
        }

        roleDetailsTableBody.innerHTML = '';

        roleDetails.forEach(detail => {
            const row = document.createElement('tr');
            row.className = 'hover:bg-gray-50';

            // Find the page name from the pages array
            const page = pages.find(p => p.id === detail.page_id);
            const pageName = page ? page.page_name : 'Unknown Page';

            row.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">${escapeHtml(pageName)}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${detail.crud_value}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">${detail.page_value}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button class="text-primary-500 hover:text-primary-700 mr-3 edit-role-detail-btn" data-id="${detail.id}">
                        Edit
                    </button>
                    <button class="text-red-500 hover:text-red-700 delete-role-detail-btn" data-id="${detail.id}">
                        Delete
                    </button>
                </td>
            `;

            roleDetailsTableBody.appendChild(row);
        });

        // Add event listeners to the buttons
        document.querySelectorAll('.edit-role-detail-btn').forEach(button => {
            button.addEventListener('click', () => {
                const detailId = button.getAttribute('data-id');
                editRoleDetail(detailId);
            });
        });

        document.querySelectorAll('.delete-role-detail-btn').forEach(button => {
            button.addEventListener('click', () => {
                const detailId = button.getAttribute('data-id');
                showDeleteRoleDetailConfirmation(detailId);
            });
        });
    }

    /**
     * Closes the role details section
     */
    function closeRoleDetails() {
        roleDetailsSection.classList.add('hidden');
        currentRoleId = null;
    }

    /**
     * Shows the modal for adding a new role
     */
    function showAddRoleModal() {
        roleModalTitle.textContent = 'Add New Role';
        roleIdInput.value = '';
        roleNameInput.value = '';
        currentRoleId = null;

        roleModal.classList.remove('hidden');
    }

    /**
     * Shows the modal for editing an existing role
     * @param {string} roleId - The ID of the role to edit
     */
    function editRole(roleId) {
        fetch(`/addi/v1/auth/roles/${roleId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch role details');
                }
                return response.json();
            })
            .then(role => {
                roleModalTitle.textContent = 'Edit Role';
                roleIdInput.value = role.id;
                roleNameInput.value = role.role_name;
                currentRoleId = role.id;

                roleModal.classList.remove('hidden');
            })
            .catch(error => {
                console.error('Error fetching role details:', error);
                alert('Failed to load role details. Please try again.');
            });
    }

    /**
     * Closes the role modal
     */
    function closeRoleModal() {
        roleModal.classList.add('hidden');
    }

    /**
     * Saves the role (create or update)
     * @param {Event} event - The form submit event
     */
    function saveRole(event) {
        event.preventDefault();

        const roleData = {
            role_name: roleNameInput.value
        };

        const url = currentRoleId 
            ? `/addi/v1/auth/roles/${currentRoleId}` 
            : '/addi/v1/auth/roles';

        const method = currentRoleId ? 'PUT' : 'POST';

        fetch(url, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(roleData)
        })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.message || 'Failed to save role');
                    });
                }
                return response.json();
            })
            .then(() => {
                closeRoleModal();
                loadRoles();
            })
            .catch(error => {
                console.error('Error saving role:', error);
                alert(error.message || 'Failed to save role. Please try again.');
            });
    }

    /**
     * Shows the delete confirmation modal for a role
     * @param {string} roleId - The ID of the role to delete
     */
    function showDeleteRoleConfirmation(roleId) {
        currentRoleId = roleId;
        deleteRoleModal.classList.remove('hidden');
    }

    /**
     * Closes the delete role confirmation modal
     */
    function closeDeleteRoleModal() {
        deleteRoleModal.classList.add('hidden');
    }

    /**
     * Deletes the current role
     */
    function deleteRole() {
        if (!currentRoleId) {
            closeDeleteRoleModal();
            return;
        }

        fetch(`/addi/v1/auth/roles/${currentRoleId}`, {
            method: 'DELETE'
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to delete role');
                }
                closeDeleteRoleModal();
                loadRoles();
                // If the role details section is open for this role, close it
                if (roleDetailsSection.classList.contains('hidden') === false) {
                    closeRoleDetails();
                }
            })
            .catch(error => {
                console.error('Error deleting role:', error);
                alert('Failed to delete role. Please try again.');
                closeDeleteRoleModal();
            });
    }

    /**
     * Shows the modal for adding a new role detail
     */
    function showAddRoleDetailModal() {
        roleDetailModalTitle.textContent = 'Add New Role Detail';
        roleDetailIdInput.value = '';
        pageIdSelect.value = '';
        crudValueInput.value = '';
        pageValueInput.value = '';
        currentRoleDetailId = null;

        roleDetailModal.classList.remove('hidden');
    }

    /**
     * Shows the modal for editing an existing role detail
     * @param {string} detailId - The ID of the role detail to edit
     */
    function editRoleDetail(detailId) {
        fetch(`/addi/v1/auth/roles_detail/${detailId}`)
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch role detail');
                }
                return response.json();
            })
            .then(detail => {
                roleDetailModalTitle.textContent = 'Edit Role Detail';
                roleDetailIdInput.value = detail.id;
                roleDetailRoleIdInput.value = detail.role_id;
                pageIdSelect.value = detail.page_id;
                crudValueInput.value = detail.crud_value;
                pageValueInput.value = detail.page_value;
                currentRoleDetailId = detail.id;

                roleDetailModal.classList.remove('hidden');
            })
            .catch(error => {
                console.error('Error fetching role detail:', error);
                alert('Failed to load role detail. Please try again.');
            });
    }

    /**
     * Closes the role detail modal
     */
    function closeRoleDetailModal() {
        roleDetailModal.classList.add('hidden');
    }

    /**
     * Saves the role detail (create or update)
     * @param {Event} event - The form submit event
     */
    function saveRoleDetail(event) {
        event.preventDefault();

        const roleDetailData = {
            role_id: roleDetailRoleIdInput.value,
            page_id: pageIdSelect.value,
            crud_value: parseInt(crudValueInput.value),
            page_value: parseInt(pageValueInput.value)
        };

        const url = currentRoleDetailId 
            ? `/addi/v1/auth/roles_detail/${currentRoleDetailId}`
            : '/addi/v1/auth/roles_detail';

        const method = currentRoleDetailId ? 'PUT' : 'POST';

        fetch(url, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(roleDetailData)
        })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.message || 'Failed to save role detail');
                    });
                }
                return response.json();
            })
            .then(() => {
                closeRoleDetailModal();
                loadRoleDetails(currentRoleId);
            })
            .catch(error => {
                console.error('Error saving role detail:', error);
                alert(error.message || 'Failed to save role detail. Please try again.');
            });
    }

    /**
     * Shows the delete confirmation modal for a role detail
     * @param {string} detailId - The ID of the role detail to delete
     */
    function showDeleteRoleDetailConfirmation(detailId) {
        currentRoleDetailId = detailId;
        deleteRoleDetailModal.classList.remove('hidden');
    }

    /**
     * Closes the delete role detail confirmation modal
     */
    function closeDeleteRoleDetailModal() {
        deleteRoleDetailModal.classList.add('hidden');
    }

    /**
     * Deletes the current role detail
     */
    function deleteRoleDetail() {
        if (!currentRoleDetailId) {
            closeDeleteRoleDetailModal();
            return;
        }

        fetch(`/addi/v1/auth/roles_detail/${currentRoleDetailId}`, {
            method: 'DELETE'
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to delete role detail');
                }
                closeDeleteRoleDetailModal();
                loadRoleDetails(currentRoleId);
            })
            .catch(error => {
                console.error('Error deleting role detail:', error);
                alert('Failed to delete role detail. Please try again.');
                closeDeleteRoleDetailModal();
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