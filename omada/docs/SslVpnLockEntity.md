# SslVpnLockEntity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the SSL VPN lock | [optional] 
**Ip** | Pointer to **string** | IP of the SSL VPN lock | [optional] 
**LeftLockTime** | Pointer to **int32** | Left lock time of the SSL VPN lock. Unit: minute. | [optional] 
**TotalLockTime** | **int32** | Total lock time of the SSL VPN lock should be within the range of 1–1080. Required. Unit: minute. | 
**Type** | **int32** | Type of the SSL VPN lock should be a value as follows: 0: username; 1: IP. Required. | 
**Username** | Pointer to **string** | Username of the SSL VPN lock | [optional] 

## Methods

### NewSslVpnLockEntity

`func NewSslVpnLockEntity(totalLockTime int32, type_ int32, ) *SslVpnLockEntity`

NewSslVpnLockEntity instantiates a new SslVpnLockEntity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSslVpnLockEntityWithDefaults

`func NewSslVpnLockEntityWithDefaults() *SslVpnLockEntity`

NewSslVpnLockEntityWithDefaults instantiates a new SslVpnLockEntity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SslVpnLockEntity) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SslVpnLockEntity) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SslVpnLockEntity) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SslVpnLockEntity) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIp

`func (o *SslVpnLockEntity) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *SslVpnLockEntity) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *SslVpnLockEntity) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *SslVpnLockEntity) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetLeftLockTime

`func (o *SslVpnLockEntity) GetLeftLockTime() int32`

GetLeftLockTime returns the LeftLockTime field if non-nil, zero value otherwise.

### GetLeftLockTimeOk

`func (o *SslVpnLockEntity) GetLeftLockTimeOk() (*int32, bool)`

GetLeftLockTimeOk returns a tuple with the LeftLockTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeftLockTime

`func (o *SslVpnLockEntity) SetLeftLockTime(v int32)`

SetLeftLockTime sets LeftLockTime field to given value.

### HasLeftLockTime

`func (o *SslVpnLockEntity) HasLeftLockTime() bool`

HasLeftLockTime returns a boolean if a field has been set.

### GetTotalLockTime

`func (o *SslVpnLockEntity) GetTotalLockTime() int32`

GetTotalLockTime returns the TotalLockTime field if non-nil, zero value otherwise.

### GetTotalLockTimeOk

`func (o *SslVpnLockEntity) GetTotalLockTimeOk() (*int32, bool)`

GetTotalLockTimeOk returns a tuple with the TotalLockTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalLockTime

`func (o *SslVpnLockEntity) SetTotalLockTime(v int32)`

SetTotalLockTime sets TotalLockTime field to given value.


### GetType

`func (o *SslVpnLockEntity) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SslVpnLockEntity) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SslVpnLockEntity) SetType(v int32)`

SetType sets Type field to given value.


### GetUsername

`func (o *SslVpnLockEntity) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *SslVpnLockEntity) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *SslVpnLockEntity) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *SslVpnLockEntity) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


