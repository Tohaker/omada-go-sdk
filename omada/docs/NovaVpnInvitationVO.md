# NovaVpnInvitationVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ctime** | Pointer to **int64** | Invitation create time, timestamp(s). | [optional] 
**Email** | Pointer to **string** | Email to send invitation. | [optional] 
**Etime** | Pointer to **int64** | Invitation expire time, unit(s). | [optional] 
**Id** | Pointer to **string** | Invitation ID | [optional] 
**Link** | Pointer to **string** | Link url of invitation | [optional] 

## Methods

### NewNovaVpnInvitationVO

`func NewNovaVpnInvitationVO() *NovaVpnInvitationVO`

NewNovaVpnInvitationVO instantiates a new NovaVpnInvitationVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNovaVpnInvitationVOWithDefaults

`func NewNovaVpnInvitationVOWithDefaults() *NovaVpnInvitationVO`

NewNovaVpnInvitationVOWithDefaults instantiates a new NovaVpnInvitationVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCtime

`func (o *NovaVpnInvitationVO) GetCtime() int64`

GetCtime returns the Ctime field if non-nil, zero value otherwise.

### GetCtimeOk

`func (o *NovaVpnInvitationVO) GetCtimeOk() (*int64, bool)`

GetCtimeOk returns a tuple with the Ctime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCtime

`func (o *NovaVpnInvitationVO) SetCtime(v int64)`

SetCtime sets Ctime field to given value.

### HasCtime

`func (o *NovaVpnInvitationVO) HasCtime() bool`

HasCtime returns a boolean if a field has been set.

### GetEmail

`func (o *NovaVpnInvitationVO) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *NovaVpnInvitationVO) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *NovaVpnInvitationVO) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *NovaVpnInvitationVO) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetEtime

`func (o *NovaVpnInvitationVO) GetEtime() int64`

GetEtime returns the Etime field if non-nil, zero value otherwise.

### GetEtimeOk

`func (o *NovaVpnInvitationVO) GetEtimeOk() (*int64, bool)`

GetEtimeOk returns a tuple with the Etime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEtime

`func (o *NovaVpnInvitationVO) SetEtime(v int64)`

SetEtime sets Etime field to given value.

### HasEtime

`func (o *NovaVpnInvitationVO) HasEtime() bool`

HasEtime returns a boolean if a field has been set.

### GetId

`func (o *NovaVpnInvitationVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NovaVpnInvitationVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NovaVpnInvitationVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NovaVpnInvitationVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLink

`func (o *NovaVpnInvitationVO) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *NovaVpnInvitationVO) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *NovaVpnInvitationVO) SetLink(v string)`

SetLink sets Link field to given value.

### HasLink

`func (o *NovaVpnInvitationVO) HasLink() bool`

HasLink returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


