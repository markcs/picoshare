"use strict";

export async function friendlyLinkDelete(friendlyName) {
  return fetch(`/api/friendly-links/${encodeURIComponent(friendlyName)}`, {
    method: "DELETE",
    credentials: "include",
  })
    .then((response) => {
      if (!response.ok) {
        return response.text().then((error) => {
          return Promise.reject(error);
        });
      }
      return Promise.resolve();
    })
    .catch((error) => {
      if (error.message) {
        return Promise.reject(
          "Failed to communicate with server" +
            (error.message ? `: ${error.message}` : ".")
        );
      }
      return Promise.reject(error);
    });
}

export async function friendlyLinkEnable(friendlyName) {
  return fetch(
    `/api/friendly-links/${encodeURIComponent(friendlyName)}/enable`,
    {
      method: "PUT",
      credentials: "include",
    }
  )
    .then((response) => {
      if (!response.ok) {
        return response.text().then((error) => {
          return Promise.reject(error);
        });
      }
      return Promise.resolve();
    })
    .catch((error) => {
      if (error.message) {
        return Promise.reject(
          "Failed to communicate with server" +
            (error.message ? `: ${error.message}` : ".")
        );
      }
      return Promise.reject(error);
    });
}

export async function friendlyLinkDisable(friendlyName) {
  return fetch(
    `/api/friendly-links/${encodeURIComponent(friendlyName)}/disable`,
    {
      method: "PUT",
      credentials: "include",
    }
  )
    .then((response) => {
      if (!response.ok) {
        return response.text().then((error) => {
          return Promise.reject(error);
        });
      }
      return Promise.resolve();
    })
    .catch((error) => {
      if (error.message) {
        return Promise.reject(
          "Failed to communicate with server" +
            (error.message ? `: ${error.message}` : ".")
        );
      }
      return Promise.reject(error);
    });
}

export async function friendlyLinkNew(
  friendlyName,
  entryID,
  label,
  urlExpirationTime,
  fileLifetime,
  maxFileBytes,
  maxFileUploads
) {
  return fetch("/api/friendly-links", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      friendlyName,
      entryID,
      label,
      urlExpirationTime,
      fileLifetime,
      maxFileBytes,
      maxFileUploads,
    }),
    credentials: "include",
  })
    .then((response) => {
      if (!response.ok) {
        return response.text().then((error) => {
          return Promise.reject(error);
        });
      }
      return Promise.resolve();
    })
    .catch((error) => {
      if (error.message) {
        return Promise.reject(
          "Failed to communicate with server" +
            (error.message ? `: ${error.message}` : ".")
        );
      }
      return Promise.reject(error);
    });
}
