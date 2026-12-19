# NovaVpnClientVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enable** | Pointer to **bool** | Whether the client is enable, true: enable; false: disable. | [optional] 
**Id** | Pointer to **string** | Client ID | [optional] 
**Invite** | Pointer to **bool** | Whether the client connecting via an invitation. | [optional] 
**Ip** | Pointer to **string** | IP Address | [optional] 
**JoinTime** | Pointer to **int64** | Join time. Unit: second. Unit: millisecond. | [optional] 
**LastSeen** | Pointer to **int64** | Last found time, timestamp (s) | [optional] 
**Mac** | Pointer to **string** | Client MAC Address | [optional] 
**Name** | Pointer to **string** | Client Name, alias | [optional] 
**Status** | Pointer to **int32** | Client connection status. 0: disconnected; 1: connected. | [optional] 
**Type** | Pointer to **string** | Device type: iPhone, Android, PC... | [optional] 
**Uptime** | Pointer to **int64** | Up time (unit: s) | [optional] 

## Methods

### NewNovaVpnClientVO

`func NewNovaVpnClientVO() *NovaVpnClientVO`

NewNovaVpnClientVO instantiates a new NovaVpnClientVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNovaVpnClientVOWithDefaults

`func NewNovaVpnClientVOWithDefaults() *NovaVpnClientVO`

NewNovaVpnClientVOWithDefaults instantiates a new NovaVpnClientVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnable

`func (o *NovaVpnClientVO) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *NovaVpnClientVO) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *NovaVpnClientVO) SetEnable(v bool)`

SetEnable sets Enable field to given value.

### HasEnable

`func (o *NovaVpnClientVO) HasEnable() bool`

HasEnable returns a boolean if a field has been set.

### GetId

`func (o *NovaVpnClientVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NovaVpnClientVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NovaVpnClientVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NovaVpnClientVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInvite

`func (o *NovaVpnClientVO) GetInvite() bool`

GetInvite returns the Invite field if non-nil, zero value otherwise.

### GetInviteOk

`func (o *NovaVpnClientVO) GetInviteOk() (*bool, bool)`

GetInviteOk returns a tuple with the Invite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvite

`func (o *NovaVpnClientVO) SetInvite(v bool)`

SetInvite sets Invite field to given value.

### HasInvite

`func (o *NovaVpnClientVO) HasInvite() bool`

HasInvite returns a boolean if a field has been set.

### GetIp

`func (o *NovaVpnClientVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *NovaVpnClientVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *NovaVpnClientVO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *NovaVpnClientVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetJoinTime

`func (o *NovaVpnClientVO) GetJoinTime() int64`

GetJoinTime returns the JoinTime field if non-nil, zero value otherwise.

### GetJoinTimeOk

`func (o *NovaVpnClientVO) GetJoinTimeOk() (*int64, bool)`

GetJoinTimeOk returns a tuple with the JoinTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJoinTime

`func (o *NovaVpnClientVO) SetJoinTime(v int64)`

SetJoinTime sets JoinTime field to given value.

### HasJoinTime

`func (o *NovaVpnClientVO) HasJoinTime() bool`

HasJoinTime returns a boolean if a field has been set.

### GetLastSeen

`func (o *NovaVpnClientVO) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *NovaVpnClientVO) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *NovaVpnClientVO) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *NovaVpnClientVO) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.

### GetMac

`func (o *NovaVpnClientVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *NovaVpnClientVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *NovaVpnClientVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *NovaVpnClientVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetName

`func (o *NovaVpnClientVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *NovaVpnClientVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *NovaVpnClientVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *NovaVpnClientVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStatus

`func (o *NovaVpnClientVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *NovaVpnClientVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *NovaVpnClientVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *NovaVpnClientVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetType

`func (o *NovaVpnClientVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NovaVpnClientVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NovaVpnClientVO) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *NovaVpnClientVO) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUptime

`func (o *NovaVpnClientVO) GetUptime() int64`

GetUptime returns the Uptime field if non-nil, zero value otherwise.

### GetUptimeOk

`func (o *NovaVpnClientVO) GetUptimeOk() (*int64, bool)`

GetUptimeOk returns a tuple with the Uptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptime

`func (o *NovaVpnClientVO) SetUptime(v int64)`

SetUptime sets Uptime field to given value.

### HasUptime

`func (o *NovaVpnClientVO) HasUptime() bool`

HasUptime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


