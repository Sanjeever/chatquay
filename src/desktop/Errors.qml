pragma Singleton
import QtQml

QtObject {
    function message(code) {
        switch (code) {
        case "":
            return "";
        case "Authentication failed":
            return qsTr("Authentication failed. Check the API key.");
        case "Configured provider is missing":
            return qsTr("The provider saved for this conversation is missing.");
        case "Rate limit reached":
            return qsTr("The provider rate limit was reached.");
        case "No usable conversation title":
            return qsTr("The model did not return a short title. Try again.");
        case "No text for conversation title":
            return qsTr("This conversation has no text to summarize.");
        case "Title queue is full":
            return qsTr("Title generation is busy. Try again shortly.");
        case "Network request failed":
            return qsTr("Network request failed.");
        case "Invalid provider URL":
            return qsTr("Enter a valid HTTP or HTTPS endpoint.");
        case "Invalid generation parameter":
            return qsTr("Check the numeric generation settings.");
        case "Unsupported database migration history":
            return qsTr("This database version is unsupported.");
        case "Required field is empty":
            return qsTr("Fill in the required fields.");
        case "Unsupported attachment":
            return qsTr("Choose a UTF-8 document or a supported image.");
        case "Cannot read attachment":
            return qsTr("Could not read the attachment.");
        case "Cannot export conversation":
            return qsTr("Could not write the Markdown file.");
        case "Choose a Markdown file":
            return qsTr("Choose a file with the .md extension.");
        case "Attachment exceeds 16 MiB":
            return qsTr("Each attachment must be 16 MiB or smaller.");
        case "Select a provider and model":
            return qsTr("Select a provider and model.");
        case "Provider reported an error":
        case "Provider rejected the request":
            return qsTr("The provider rejected the request. Check the model and settings.");
        case "Invalid provider stream":
        case "Incomplete provider stream":
            return qsTr("The response stream ended incorrectly.");
        case "Tool round limit reached":
            return qsTr("The tool call limit was reached.");
        case "Cannot open database":
            return qsTr("Could not open the conversation database.");
        default:
            if (code.includes("MCP"))
                return qsTr("MCP request failed. Check the server and arguments.");
            if (code.includes("Credential") || code.includes("Keychain"))
                return qsTr("Could not access the system credential store.");
            return qsTr("The operation could not be completed.");
        }
    }
}
