using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace ChatQuay.Infrastructure.Persistence.Migrations
{
    /// <inheritdoc />
    public partial class AddContextTokenLimit : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.AddColumn<int>(
                name: "context_token_limit",
                table: "conversations",
                type: "INTEGER",
                nullable: true);

            migrationBuilder.AddColumn<int>(
                name: "context_token_limit",
                table: "assistants",
                type: "INTEGER",
                nullable: true);
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.DropColumn(
                name: "context_token_limit",
                table: "conversations");

            migrationBuilder.DropColumn(
                name: "context_token_limit",
                table: "assistants");
        }
    }
}
