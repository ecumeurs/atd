<?php

namespace Tests\Unit;

use PHPUnit\Framework\TestCase;

final class UserTest extends TestCase
{
    // @link-test [[rule_a]] want: UserTest::testLogin
    public function testLogin(): void
    {
        $this->assertTrue(true);
    }

    /**
     * @test
     * @link-test [[rule_a]] want: UserTest::it_logs_out
     */
    public function it_logs_out(): void {}
}
